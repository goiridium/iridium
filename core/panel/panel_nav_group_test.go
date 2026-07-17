package panel

import (
	"net/http"
	"testing"

	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type trackingNavGroup struct {
	*IPanel.PanelNavElement
	registered bool
}

func (g *trackingNavGroup) RegisterRoutes(wrapper.IMux) {
	g.registered = true
}

func (g *trackingNavGroup) IsPanelGroupChild() {}

func (g *trackingNavGroup) NestUnder(string) {}

func TestPanelItemsAcceptNavigationGroups(t *testing.T) {
	group := pagepanel.NewPanelNavGroup("Settings")
	panel := NewPanel(http.NewServeMux()).PanelItems(group)

	if len(panel.panelItems) != 1 || panel.panelItems[0] != group {
		t.Fatal("expected panel to retain the navigation group as a panel item")
	}
	if len(panel.panelPages) != 0 {
		t.Fatal("navigation groups must not be stored as renderable panel pages")
	}
}

func TestPanelRegistersNavigationGroupRoutes(t *testing.T) {
	group := &trackingNavGroup{PanelNavElement: IPanel.NewPanelNavElement("Settings", "/settings")}
	group.Navigable = false
	panel := NewPanel(http.NewServeMux()).PanelItems(group)

	panel.registerPanelItems()
	if !group.registered {
		t.Fatal("expected panel route registration to include navigation groups")
	}
}

func TestPanelItemsMixPagesGroupsAndResources(t *testing.T) {
	page := pagepanel.NewCustomPanelPage("Dashboard", "/dashboard")
	group := pagepanel.NewPanelNavGroup("Settings")
	res := resource.NewResource[struct{}]("Users")
	panel := NewPanel(http.NewServeMux()).PanelItems(page, group, res)

	if len(panel.panelItems) != 3 {
		t.Fatalf("registered %d panel items, want 3", len(panel.panelItems))
	}
	if panel.panelPages[page.GetSlug()] != page {
		t.Fatal("expected page lookup index to retain the panel page")
	}
	if panel.resources[res.GetSlug()] != res {
		t.Fatal("expected resource lookup index to retain the resource")
	}
}
