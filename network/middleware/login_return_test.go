package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/gorilla/sessions"
)

// A guest goes to the panel's login page with the page they asked for in
// ?return=, which the login page sends them back to (ctx.ReturnPage).
func TestRequireUserAccountSendsGuestsToLoginWithTheirPage(t *testing.T) {
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	testauth.Use(t)

	panel := http.NewServeMux()
	panel.Handle("/", RequireUserAccount(okHandler))
	// The panel routes requests with its prefix stripped, as Iridium does.
	mounted := http.StripPrefix("/admin", panel)

	cases := []struct {
		name    string
		request func() *http.Request
		header  string
		want    string
	}{
		{
			name:    "a page",
			request: func() *http.Request { return httptest.NewRequest(http.MethodGet, "/admin/orders?page=2", nil) },
			header:  "Location",
			want:    "/admin/login?return=%2Fadmin%2Forders%3Fpage%3D2",
		},
		{
			name:    "the panel's root",
			request: func() *http.Request { return httptest.NewRequest(http.MethodGet, "/admin/", nil) },
			header:  "Location",
			want:    "/admin/login",
		},
		{
			name: "an htmx request, from the page it was made on",
			request: func() *http.Request {
				request := httptest.NewRequest(http.MethodGet, "/admin/orders/table", nil)
				request.Header.Set("HX-Request", "true")
				request.Header.Set("HX-Current-Url", "http://example.com/admin/orders?page=3")
				return request
			},
			header: "HX-Redirect",
			want:   "/admin/login?return=%2Fadmin%2Forders%3Fpage%3D3",
		},
		{
			name:    "a form post, whose route may answer only posts",
			request: func() *http.Request { return httptest.NewRequest(http.MethodPost, "/admin/orders/1/delete", nil) },
			header:  "Location",
			want:    "/admin/login",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			mounted.ServeHTTP(response, withPanelPath(c.request(), "/admin"))
			if got := response.Header().Get(c.header); got != c.want {
				t.Fatalf("%s %q (status %d), want %q", c.header, got, response.Code, c.want)
			}
		})
	}
}
