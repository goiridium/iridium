package panel_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/middleware"
)

// A page's first stream starts with the refreshes sent since the page was
// requested, so the page says when that was, and not when it was rendered: a
// change saved while its rows were being read may not be among them.
func TestAPageSaysWhenItWasRequested(t *testing.T) {
	defaults.RegisterDefaultViews()
	previous := apptest.Config()
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	t.Cleanup(func() { apptest.SetConfig(previous) })

	var read time.Time
	base := http.NewServeMux()
	panel.New(base).Path("admin").
		PanelMiddleware(middleware.Spa).
		PanelItems(pages.NewCustomPanelPage("Cities", "/cities").Content(templ.ComponentFunc(
			func(_ context.Context, w io.Writer) error {
				read = time.Now()
				time.Sleep(20 * time.Millisecond)
				_, err := io.WriteString(w, "rows")
				return err
			}))).
		StandalonePages(pages.NewStandaloneFormPage[standaloneFeedback]("Feedback", "feedback",
			form.New[standaloneFeedback](nil).Schema(fields.NewInput[standaloneFeedback]("Message")))).
		RegisterRoutes()

	stamp := regexp.MustCompile(`x-data="global_sse"[^>]* data-sse-since="(\d+)"`)
	for name, target := range map[string]string{"a panel page": "/admin/cities", "a standalone page": "/admin/feedback"} {
		sent := time.Now()
		read = time.Time{}
		response := httptest.NewRecorder()
		base.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if read.IsZero() {
			read = time.Now()
		}
		found := stamp.FindStringSubmatch(response.Body.String())
		if response.Code != http.StatusOK || found == nil {
			t.Errorf("%s: status %d, says when it was requested: %t", name, response.Code, found != nil)
			continue
		}
		requested, _ := strconv.ParseInt(found[1], 10, 64)
		if requested < sent.UnixMilli() || requested > read.UnixMilli() {
			t.Errorf("%s: requested at %d, want between %d (sent) and %d (its rows read)",
				name, requested, sent.UnixMilli(), read.UnixMilli())
		}
	}
}
