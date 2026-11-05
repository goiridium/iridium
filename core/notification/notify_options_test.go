package notification

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context"
)

// TimeoutMs(0) reached the client as 0, which it read as "no timeout given"
// and showed the toast for 5 seconds; and MustBeDismissed with NotDismissable
// made a toast nobody could close until a reload. A toast without a timeout
// stays until dismissed, and one that must be dismissed can be.
func TestToastTimeoutAndDismissOptions(t *testing.T) {
	ctx := context.NewContext(httptest.NewRequest("POST", "/", nil), httptest.NewRecorder())
	for name, tc := range map[string]struct {
		toast            *Notification
		stays, closeable bool
	}{
		"default":                      {New("Saved"), false, true},
		"no timeout":                   {New("Saved").TimeoutMs(0), true, true},
		"must be dismissed, no button": {New("Saved").MustBeDismissed().NotDismissable(), true, true},
		"times out without a button":   {New("Saved").NotDismissable(), false, false},
	} {
		cmd := generateNotifyCmd(&ctx, nil, tc.toast, "")
		if cmd.MustBeDismissed != tc.stays || cmd.Dismissable != tc.closeable {
			t.Errorf("%s: stays %t, closeable %t; want %t, %t", name, cmd.MustBeDismissed, cmd.Dismissable, tc.stays, tc.closeable)
		}
	}
}
