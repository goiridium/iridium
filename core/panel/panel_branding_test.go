package panel_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/internal/apptest"
)

// A panel copied AppName, AppDescription and AppIcon when panel.New ran, so a
// panel built before NewApp(cfg) showed "Iridium / v0.1.0". The top
// menu reads them when the panel renders; the panel's own title wins.
func TestPanelBrandingReadsTheConfigWhenItRenders(t *testing.T) {
	plain := panel.New(http.NewServeMux())
	own := panel.New(http.NewServeMux()).NavTopTitle("Back office")
	previousName, previousDescription := apptest.Config().AppName, apptest.Config().AppDescription
	apptest.Config().AppName, apptest.Config().AppDescription = "Acme", "Orders"
	t.Cleanup(func() { apptest.Config().AppName, apptest.Config().AppDescription = previousName, previousDescription })

	menu := plain.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil)).NavTopMenu
	if menu.TitleStr != "Acme" || menu.DescriptionStr != "Orders" {
		t.Errorf("a panel built before the config shows %q / %q, want Acme / Orders", menu.TitleStr, menu.DescriptionStr)
	}
	if got := own.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil)).NavTopMenu; got.TitleStr != "Back office" || got.DescriptionStr != "Orders" {
		t.Errorf("a panel's own title: %q / %q", got.TitleStr, got.DescriptionStr)
	}
}
