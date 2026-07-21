package panel

import (
	"testing"

	"github.com/a-h/templ"
)

func TestNotificationTriggerIsAvailableWhenNavigationMovesToTheTop(t *testing.T) {
	concrete := &PanelConcrete{
		navStyle:                     NavLeft,
		PersistedNotificationTrigger: templ.NopComponent,
	}
	if concrete.CreateNavBar().PersistedNotificationTrigger == nil {
		t.Fatal("expected top navigation to retain the notification trigger")
	}
}
