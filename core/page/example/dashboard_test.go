package example

import (
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/panel"
)

func TestDefaultDashboardRegistersAsPanelItem(t *testing.T) {
	dashboard := GetDefaultDashboard()

	var item IPanel.IPanelItem = dashboard
	registered := panel.NewPanel(http.NewServeMux()).PanelItems(item)

	if len(registered.GetPanelPages()) != 1 {
		t.Fatalf("registered %d panel pages, want 1", len(registered.GetPanelPages()))
	}
}
