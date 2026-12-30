package id_test

import (
	stdctx "context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/iridium/id"
)

func TestGetRandCmpID_NotEmpty(t *testing.T) {
	t.Parallel()
	got := id.GetRandCmpID()
	if got == "" {
		t.Error("GetRandCmpID should never return empty string")
	}
}

func TestGetRandCmpID_Unique(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		cid := id.GetRandCmpID()
		if seen[cid] {
			t.Errorf("duplicate ID generated: %q", cid)
			return
		}
		seen[cid] = true
	}
}

func TestGetRandCmpID_Length(t *testing.T) {
	t.Parallel()
	// Max total length = len("iridium-") + 24 = 32
	got := id.GetRandCmpID()
	if len(got) > 32 {
		t.Errorf("ID too long: len=%d, max=32, got %q", len(got), got)
	}
	if len(got) < len("iridium-")+1 {
		t.Errorf("ID too short: len=%d, got %q", len(got), got)
	}
}

func TestPrefixedCmpID_KeepsPrefix(t *testing.T) {
	t.Parallel()
	got := id.PrefixedCmpID("events")
	if !strings.HasPrefix(got, "events-") {
		t.Errorf("expected prefix %q, got %q", "events-", got)
	}
	// The shared prefix must match itself so SSE UpdateByFEIDPrefix("events")
	// (a DOM [id^="events"] match) catches every sibling.
	if !strings.HasPrefix(got, "events") {
		t.Errorf("id %q should match prefix scan for %q", got, "events")
	}
}

func TestPrefixedCmpID_UniquePerCall(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		cid := id.PrefixedCmpID("events")
		if seen[cid] {
			t.Errorf("duplicate prefixed ID generated: %q", cid)
			return
		}
		seen[cid] = true
	}
}

func TestPrefixedCmpID_EmptyPrefixFallsBack(t *testing.T) {
	t.Parallel()
	got := id.PrefixedCmpID("")
	if !strings.HasPrefix(got, "iridium-") {
		t.Errorf("empty prefix should fall back to GetRandCmpID, got %q", got)
	}
}

func TestSanitizeFEID(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"events-1a2b3c":          "events-1a2b3c",
		"with_underscore":        "with_underscore",
		"drop spaces and !@#$%^": "dropspacesand",
		`</script><b>`:           "scriptb",
		"":                       "",
	}
	for in, want := range cases {
		if got := id.SanitizeFEID(in); got != want {
			t.Errorf("SanitizeFEID(%q) = %q, want %q", in, got, want)
		}
	}

	long := strings.Repeat("a", 300)
	if got := id.SanitizeFEID(long); len(got) != 128 {
		t.Errorf("expected length cap of 128, got %d", len(got))
	}
}

// A form widget and a modal's form draw their own ids, as their definition may
// be on the page too.
func TestRedraw(t *testing.T) {
	t.Parallel()
	random, prefixed, chosen := id.NewFEIDable(), id.NewFEIDable(), id.NewFEIDable()
	prefixed.SetFEIDPrefix("events")
	chosen.SetFEID("events-list")
	for _, f := range []*id.FEIDable{random, prefixed, chosen} {
		before := f.GetFEID()
		f.Redraw()
		if kept := f.GetFEID() == before; kept != (f == chosen) {
			t.Errorf("%q became %q", before, f.GetFEID())
		}
	}
	if !strings.HasPrefix(random.GetFEID(), "iridium-") || !strings.HasPrefix(prefixed.GetFEID(), "events-") {
		t.Errorf("drawn again without their prefixes: %q, %q", random.GetFEID(), prefixed.GetFEID())
	}

	// The id an app computes stays, and so does its fallback's prefix.
	computed := id.NewFEIDable()
	computed.SetFEIDFn(func(*ctxbase.Context) (string, error) { return "from-fn", nil })
	computed.Redraw()
	c := ctxbase.NewContext(httptest.NewRequest(http.MethodGet, "/x", nil), nil)
	if got := computed.ResolveFEID(&c); got != "from-fn" {
		t.Errorf("the computed id became %q", got)
	}
}

func TestResolveFEID_Precedence(t *testing.T) {
	t.Parallel()
	const static = "iridium-static"

	// newCtx builds a bare context.Context for a request, optionally carrying a
	// host-supplied FEIDOverride value.
	newCtx := func(r *http.Request, override string) *ctxbase.Context {
		if override != "" {
			r = r.WithContext(stdctx.WithValue(r.Context(), ctxkeys.FEIDOverride, override))
		}
		c := ctxbase.NewContext(r, nil)
		return &c
	}

	fnFEIDable := func(static, ret string) *id.FEIDable {
		f := id.StaticFEIDable(static)
		f.SetFEIDFn(func(*ctxbase.Context) (string, error) { return ret, nil })
		return f
	}

	// 1. The "feid" query param wins over the resolver and context override, so
	// a refresh always re-renders with the id the client already holds.
	f := fnFEIDable(static, "from-fn")
	c := newCtx(httptest.NewRequest(http.MethodGet, "/x?feid=from-q", nil), "from-ctx")
	if got := f.ResolveFEID(c); got != "from-q" {
		t.Errorf("query param should win: got %q", got)
	}

	// 2. The resolver beats the context override and static.
	f = fnFEIDable(static, "from-fn")
	c = newCtx(httptest.NewRequest(http.MethodGet, "/x", nil), "from-ctx")
	if got := f.ResolveFEID(c); got != "from-fn" {
		t.Errorf("resolver should win over context/static: got %q", got)
	}

	// 3. Context override used when no query param and an empty resolver.
	f = fnFEIDable(static, "")
	c = newCtx(httptest.NewRequest(http.MethodGet, "/x", nil), "from-ctx")
	if got := f.ResolveFEID(c); got != "from-ctx" {
		t.Errorf("context override should be used: got %q", got)
	}

	// 4. Static FEID is the final fallback.
	f = id.StaticFEIDable(static)
	c = newCtx(httptest.NewRequest(http.MethodGet, "/x", nil), "")
	if got := f.ResolveFEID(c); got != static {
		t.Errorf("static FEID should be the fallback: got %q", got)
	}

	// nil context falls back to static.
	f = id.StaticFEIDable(static)
	if got := f.ResolveFEID(nil); got != static {
		t.Errorf("nil context should fall back to static: got %q", got)
	}
}
