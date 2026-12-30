package panel_test

import (
	"net/http"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/core/panel"
)

// HideTopBar takes the header actions and the notification bell with it, and
// nothing said so: an app that set them found them nowhere on a desktop.
func TestAHiddenTopBarThatHoldsControlsIsLogged(t *testing.T) {
	bell := notification.NewPersistedCentre(slicestore.New(&[]*notification.Record{}, nil), func() *notification.Record {
		return &notification.Record{}
	})
	for name, tc := range map[string]struct {
		set  func(p *panel.Panel) *panel.Panel
		want string
	}{
		"header actions": {func(p *panel.Panel) *panel.Panel {
			return p.HideTopBar().HeaderActions(panel.NewHeaderAction("guide"))
		}, "shows no header actions."},
		"a bell": {func(p *panel.Panel) *panel.Panel {
			return p.HideTopBar().PersistedNotifications(bell)
		}, "shows no notification bell."},
		"both, in a style picked per request": {func(p *panel.Panel) *panel.Panel {
			return p.HideTopBar().HeaderActions(panel.NewHeaderAction("guide")).PersistedNotifications(bell).
				SidebarStyleFn(func(*ctxbase.Context) (panel.SidebarStyle, error) { return panel.SidebarModern, nil })
		}, "shows no header actions or notification bell."},
		"nothing but Iridium's own controls": {func(p *panel.Panel) *panel.Panel { return p.HideTopBar() }, ""},
		"a bar that comes out": {func(p *panel.Panel) *panel.Panel {
			return p.RevealTopBar().PersistedNotifications(bell)
		}, ""},
		"the modern sidebar, which holds them": {func(p *panel.Panel) *panel.Panel {
			return p.HideTopBar().PersistedNotifications(bell).SidebarStyle(panel.SidebarModern)
		}, ""},
		"top navigation, which holds them": {func(p *panel.Panel) *panel.Panel {
			return p.HideTopBar().PersistedNotifications(bell).NavStyle(panel.NavTop)
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			log := captureWarnings(t)
			tc.set(panel.New(http.NewServeMux()).Path("/bare").SidebarStyle(panel.SidebarTraditional)).RegisterRoutes()

			found := log.mentioning("The panel at /bare hides its top bar")
			if tc.want == "" {
				if len(found) > 0 {
					t.Fatalf("a warning about nothing: %q", found)
				}
				return
			}
			if len(found) != 1 || len(log.mentioning(tc.want)) != 1 {
				t.Fatalf("want one warning with %q, got %q", tc.want, found)
			}
		})
	}
}
