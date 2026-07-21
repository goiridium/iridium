package hooks

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
)

func RegisterHooks() {
	bootstrap.RegisterStaticView(RootTop, templ.NopComponent)
	bootstrap.RegisterStaticView(RootBottom, templ.NopComponent)
	bootstrap.RegisterStaticView(MainTop, templ.NopComponent)
	bootstrap.RegisterStaticView(LeftHeaderActionsBefore, templ.NopComponent)
	bootstrap.RegisterStaticView(LeftHeaderActionsAfter, templ.NopComponent)
	bootstrap.RegisterStaticView(CentreHeaderActions, templ.NopComponent)
	bootstrap.RegisterStaticView(RightHeaderActionsBefore, templ.NopComponent)
	bootstrap.RegisterStaticView(RightHeaderActionsAfter, templ.NopComponent)
	bootstrap.RegisterStaticView(PersistedNotificationPanelHeaderActions, templ.NopComponent)
	bootstrap.RegisterStaticView(PersistedNotificationPanelContentBefore, templ.NopComponent)
	bootstrap.RegisterStaticView(PersistedNotificationPanelContentAfter, templ.NopComponent)
	bootstrap.RegisterStaticView(NavLeftTop, templ.NopComponent)
	bootstrap.RegisterStaticView(NavLeftBottom, templ.NopComponent)
	bootstrap.RegisterStaticView(ContentTop, templ.NopComponent)
	bootstrap.RegisterStaticView(ContentBottom, templ.NopComponent)
	bootstrap.RegisterStaticView(ContentWideTop, templ.NopComponent)
	bootstrap.RegisterStaticView(ContentWideBottom, templ.NopComponent)
}
