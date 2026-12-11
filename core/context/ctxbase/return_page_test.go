package ctxbase

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxkeys"
)

func TestReturnPageStaysInThePanel(t *testing.T) {
	cases := map[string]struct {
		page string
		ok   bool
	}{
		"/admin/orders?page=2":          {"/admin/orders?page=2", true},
		"/admin":                        {"/admin", true},
		"/admin/":                       {"/admin/", true},
		"":                              {"", false},
		"/administrator":                {"", false},
		"/elsewhere":                    {"", false},
		"https://evil.example/admin":    {"", false},
		"//evil.example/admin":          {"", false},
		`/\evil.example`:                {"", false},
		"/admin/../elsewhere":           {"", false},
		"/admin/%2e%2e/elsewhere":       {"", false},
		"/admin/..%2felsewhere":         {"", false},
		"javascript:alert(1)":           {"", false},
		"/admin/orders\nLocation: evil": {"", false},
	}
	for raw, want := range cases {
		request := httptest.NewRequest(http.MethodGet, "/admin/login?"+url.Values{"return": {raw}}.Encode(), nil)
		ctx := NewContext(request.WithContext(context.WithValue(request.Context(), ctxkeys.PanelPath, "/admin")), httptest.NewRecorder())
		if page, ok := ctx.ReturnPage(); page != want.page || ok != want.ok {
			t.Errorf("return=%q: ReturnPage() = (%q, %v), want (%q, %v)", raw, page, ok, want.page, want.ok)
		}
	}
}

func TestReturnPageReadsTheLoginPageAFormWasPostedFrom(t *testing.T) {
	post := func(current string) *Context {
		request := httptest.NewRequest(http.MethodPost, "/admin/login/form/action", nil)
		request.Header.Set("HX-Current-Url", current)
		ctx := NewContext(request.WithContext(context.WithValue(request.Context(), ctxkeys.PanelPath, "/admin")), httptest.NewRecorder())
		return &ctx
	}
	if page, ok := post("http://example.com/admin/login?return=%2Fadmin%2Forders").ReturnPage(); !ok || page != "/admin/orders" {
		t.Errorf("from the login page: ReturnPage() = (%q, %v), want /admin/orders", page, ok)
	}
	// Another site's page names no page of this one.
	if page, ok := post("http://elsewhere.example/admin/login?return=%2Fadmin%2Forders").ReturnPage(); ok {
		t.Errorf("from another site: ReturnPage() = %q, want none", page)
	}
	if page, ok := post("http://example.com/admin/login").ReturnPage(); ok {
		t.Errorf("without ?return=: ReturnPage() = %q, want none", page)
	}
}
