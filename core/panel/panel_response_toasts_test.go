package panel_test

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/wrapper"
)

// The answer to an htmx request ends with the toasts the request sent, on
// every page of a panel with the usual middleware, compressed or not.
func TestEveryPagesResponsesCarryTheirToasts(t *testing.T) {
	defaults.RegisterDefaultViews()
	previous := apptest.Config()
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	t.Cleanup(func() { apptest.SetConfig(previous) })

	// long is markup Compression compresses; short stays under its minimum.
	const long, short = 4000, 10
	size := long
	answer := func(mux wrapper.IMux) {
		mux.HandleFunc("POST /save", func(w http.ResponseWriter, r *http.Request) {
			ctx := ctxbase.NewContext(r, w)
			notification.New("Saved").Success().Send(&ctx)
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<p>"+strings.Repeat("x", size)+"</p>")
		})
	}
	feedback := form.New[standaloneFeedback](nil).
		Schema(fields.NewInput[standaloneFeedback]("Message"))
	base := http.NewServeMux()
	panel.New(base).Path("admin").
		PanelMiddleware(middleware.Compression, middleware.Spa, middleware.ErrorPages).
		PanelItems(
			pages.NewCustomPanelPage("Reports", "/reports").CustomRoutes(answer),
			pages.NewCustomPanelPage("Welcome", "/welcome").SkipAuth().CustomRoutes(answer),
			pages.NewCustomPanelPage("Bare", "/bare").SkipAuth().SkipPanel().CustomRoutes(answer),
		).
		StandalonePages(
			pages.NewStandaloneFormPage[standaloneFeedback]("Feedback", "feedback", feedback).CustomRoutes(answer),
		).
		RegisterRoutes()

	for _, size = range []int{long, short} {
		for _, page := range []string{"reports", "welcome", "bare", "feedback"} {
			request := httptest.NewRequest(http.MethodPost, "/admin/"+page+"/save", nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("Accept-Encoding", "gzip")
			response := httptest.NewRecorder()
			base.ServeHTTP(response, request)

			body := response.Body.String()
			if response.Header().Get("Content-Encoding") == "gzip" {
				unzipped, err := gzip.NewReader(response.Body)
				if err != nil {
					t.Fatal(err)
				}
				content, err := io.ReadAll(unzipped)
				if err != nil {
					t.Fatal(err)
				}
				body = string(content)
			}
			if !strings.HasPrefix(body, "<p>x") {
				t.Fatalf("POST /admin/%s/save answered %d: %q", page, response.Code, body)
			}
			if strings.Count(body, "<!--iridium-toasts:") != 1 || !strings.HasSuffix(body, "-->") {
				t.Errorf("the %d-byte answer from %s doesn't end with its toast", size, page)
			}
		}
	}
}
