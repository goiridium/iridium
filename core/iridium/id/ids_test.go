package id_test

import (
	stdctx "context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/iridium/id"
)

func TestGetRandCmpId_NotEmpty(t *testing.T) {
	t.Parallel()
	got := id.GetRandCmpId()
	if got == "" {
		t.Error("GetRandCmpId should never return empty string")
	}
}

func TestGetRandCmpId_Unique(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		cid := id.GetRandCmpId()
		if seen[cid] {
			t.Errorf("duplicate ID generated: %q", cid)
			return
		}
		seen[cid] = true
	}
}

func TestGetRandCmpId_Length(t *testing.T) {
	t.Parallel()
	// Max total length = len("iridium-") + 24 = 32
	got := id.GetRandCmpId()
	if len(got) > 32 {
		t.Errorf("ID too long: len=%d, max=32, got %q", len(got), got)
	}
	if len(got) < len("iridium-")+1 {
		t.Errorf("ID too short: len=%d, got %q", len(got), got)
	}
}

func TestPrefixedCmpId_KeepsPrefix(t *testing.T) {
	t.Parallel()
	got := id.PrefixedCmpId("events")
	if !strings.HasPrefix(got, "events-") {
		t.Errorf("expected prefix %q, got %q", "events-", got)
	}
	// The shared prefix must match itself so SSE UpdateByFeIDPrefix("events")
	// (a DOM [id^="events"] match) catches every sibling.
	if !strings.HasPrefix(got, "events") {
		t.Errorf("id %q should match prefix scan for %q", got, "events")
	}
}

func TestPrefixedCmpId_UniquePerCall(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		cid := id.PrefixedCmpId("events")
		if seen[cid] {
			t.Errorf("duplicate prefixed ID generated: %q", cid)
			return
		}
		seen[cid] = true
	}
}

func TestPrefixedCmpId_EmptyPrefixFallsBack(t *testing.T) {
	t.Parallel()
	got := id.PrefixedCmpId("")
	if !strings.HasPrefix(got, "iridium-") {
		t.Errorf("empty prefix should fall back to GetRandCmpId, got %q", got)
	}
}

func TestSanitizeFEId(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"events-1a2b3c":          "events-1a2b3c",
		"with_underscore":        "with_underscore",
		"drop spaces and !@#$%^": "dropspacesand",
		`</script><b>`:           "scriptb",
		"":                       "",
	}
	for in, want := range cases {
		if got := id.SanitizeFEId(in); got != want {
			t.Errorf("SanitizeFEId(%q) = %q, want %q", in, got, want)
		}
	}

	long := strings.Repeat("a", 300)
	if got := id.SanitizeFEId(long); len(got) != 128 {
		t.Errorf("expected length cap of 128, got %d", len(got))
	}
}

func TestResolveFEId_Precedence(t *testing.T) {
	t.Parallel()
	const static = "iridium-static"

	// newCtx builds a bare context.Context for a request, optionally carrying a
	// host-supplied FEIdOverride value.
	newCtx := func(r *http.Request, override string) *context.Context {
		if override != "" {
			r = r.WithContext(stdctx.WithValue(r.Context(), ctxkeys.FEIdOverride, override))
		}
		c := context.NewContext(r, nil)
		return &c
	}

	fnFEIdable := func(static, ret string) *id.FEIdable {
		f := id.StaticFEIdable(static)
		f.SetFEIdFn(func(*context.Context) string { return ret })
		return f
	}

	// 1. The "feid" query param wins over the resolver and context override, so
	// a refresh always re-renders with the id the client already holds.
	f := fnFEIdable(static, "from-fn")
	c := newCtx(httptest.NewRequest(http.MethodGet, "/x?feid=from-q", nil), "from-ctx")
	if got := f.ResolveFEId(c); got != "from-q" {
		t.Errorf("query param should win: got %q", got)
	}

	// 2. The resolver beats the context override and static.
	f = fnFEIdable(static, "from-fn")
	c = newCtx(httptest.NewRequest(http.MethodGet, "/x", nil), "from-ctx")
	if got := f.ResolveFEId(c); got != "from-fn" {
		t.Errorf("resolver should win over context/static: got %q", got)
	}

	// 3. Context override used when no query param and an empty resolver.
	f = fnFEIdable(static, "")
	c = newCtx(httptest.NewRequest(http.MethodGet, "/x", nil), "from-ctx")
	if got := f.ResolveFEId(c); got != "from-ctx" {
		t.Errorf("context override should be used: got %q", got)
	}

	// 4. Static FeId is the final fallback.
	f = id.StaticFEIdable(static)
	c = newCtx(httptest.NewRequest(http.MethodGet, "/x", nil), "")
	if got := f.ResolveFEId(c); got != static {
		t.Errorf("static FeId should be the fallback: got %q", got)
	}

	// nil context falls back to static.
	f = id.StaticFEIdable(static)
	if got := f.ResolveFEId(nil); got != static {
		t.Errorf("nil context should fall back to static: got %q", got)
	}
}
