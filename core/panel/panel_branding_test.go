package panel_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/panel"
)

// A panel copied AppName, AppDescription and AppIcon when NewPanel ran, so a
// panel built before NewIridiumApp(cfg) showed "Iridium / v0.1.0". The top
// menu reads them when the panel renders; the panel's own title wins.
func TestPanelBrandingReadsTheConfigWhenItRenders(t *testing.T) {
	plain := panel.NewPanel(http.NewServeMux())
	own := panel.NewPanel(http.NewServeMux()).NavTopTitle("Back office")
	previousName, previousDescription := config.Config.AppName, config.Config.AppDescription
	config.Config.AppName, config.Config.AppDescription = "Acme", "Orders"
	t.Cleanup(func() { config.Config.AppName, config.Config.AppDescription = previousName, previousDescription })

	menu := plain.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil)).NavTopMenu
	if menu.TitleStr != "Acme" || menu.DescriptionStr != "Orders" {
		t.Errorf("a panel built before the config shows %q / %q, want Acme / Orders", menu.TitleStr, menu.DescriptionStr)
	}
	if got := own.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil)).NavTopMenu; got.TitleStr != "Back office" || got.DescriptionStr != "Orders" {
		t.Errorf("a panel's own title: %q / %q", got.TitleStr, got.DescriptionStr)
	}
}
