package panel

import (
	"net/http"
	"testing"

	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type trackingNavGroup struct {
	*IPanel.PanelNavElement
	registered bool
}

func (g *trackingNavGroup) RegisterRoutes(wrapper.IMux) {
	g.registered = true
}

func TestPanelRegistersNavigationGroupsSeparatelyFromPages(t *testing.T) {
	group := pagepanel.NewPanelNavGroup("Settings")
	panel := NewPanel(http.NewServeMux()).PanelNavGroups(group)

	if got := panel.panelNavGroups[group.GetSlug()]; got != group {
		t.Fatal("expected panel to retain the navigation group")
	}
	if len(panel.panelPages) != 0 {
		t.Fatal("navigation groups must not be stored as renderable panel pages")
	}
}

func TestPanelRegistersNavigationGroupRoutes(t *testing.T) {
	group := &trackingNavGroup{PanelNavElement: IPanel.NewPanelNavElement("Settings", "/settings")}
	group.Navigable = false
	panel := NewPanel(http.NewServeMux()).PanelNavGroups(group)

	panel.registerPages()
	if !group.registered {
		t.Fatal("expected panel route registration to include navigation groups")
	}
}
