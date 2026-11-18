package hooks

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterHooks() {
	registry.RegisterStaticView(RootTop, templ.NopComponent)
	registry.RegisterStaticView(RootBottom, templ.NopComponent)
	registry.RegisterStaticView(MainTop, templ.NopComponent)
	registry.RegisterStaticView(LeftHeaderActionsBefore, templ.NopComponent)
	registry.RegisterStaticView(LeftHeaderActionsAfter, templ.NopComponent)
	registry.RegisterStaticView(CentreHeaderActions, templ.NopComponent)
	registry.RegisterStaticView(RightHeaderActionsBefore, templ.NopComponent)
	registry.RegisterStaticView(RightHeaderActionsAfter, templ.NopComponent)
	registry.RegisterStaticView(PersistedNotificationPanelHeaderActions, templ.NopComponent)
	registry.RegisterStaticView(PersistedNotificationPanelContentBefore, templ.NopComponent)
	registry.RegisterStaticView(PersistedNotificationPanelContentAfter, templ.NopComponent)
	registry.RegisterStaticView(NavLeftTop, templ.NopComponent)
	registry.RegisterStaticView(NavLeftBottom, templ.NopComponent)
	registry.RegisterStaticView(ContentTop, templ.NopComponent)
	registry.RegisterStaticView(ContentBottom, templ.NopComponent)
	registry.RegisterStaticView(ContentWideTop, templ.NopComponent)
	registry.RegisterStaticView(ContentWideBottom, templ.NopComponent)
}
