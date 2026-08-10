package panel

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/layout/navigation"
)

func TestNotificationTriggerIsAvailableWhenNavigationMovesToTheTop(t *testing.T) {
	concrete := &PanelConcrete{
		navStyle: NavLeft,
		navBarObj: &navigation.NavBar{
			PersistedNotificationTrigger: templ.NopComponent,
		},
	}
	if concrete.GetNavBar().PersistedNotificationTrigger == nil {
		t.Fatal("expected top navigation to retain the notification trigger")
	}
}
