package example

import (
	"net/http"
	"testing"

	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
)

func TestDefaultDashboardRegistersAsPanelItem(t *testing.T) {
	dashboard := GetDefaultDashboard()

	var item pages.IPanelItem = dashboard
	registered := panel.New(http.NewServeMux()).PanelItems(item)

	if len(registered.GetPanelPages()) != 1 {
		t.Fatalf("registered %d panel pages, want 1", len(registered.GetPanelPages()))
	}
}
