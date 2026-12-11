package sse

import (
	"testing"
	"time"
)

func addPanelClient(b *Broker, userID string, panelPath string) chan string {
	ch := make(chan string, ClientMessageBufferSize)
	b.NewClients <- clientConnection{Channel: ch, UserID: userID, Authorized: true, PanelPath: panelPath}
	time.Sleep(10 * time.Millisecond)
	return ch
}

// The broker is shared by every panel. What one panel sends through its view
// reaches that panel's streams only; unscoped messages still reach everyone.
func TestForPanelScopesMessagesToThePanelsStreams(t *testing.T) {
	b := NewBroker().Start()
	admin := addPanelClient(b, "7", "/admin")
	portal := addPanelClient(b, "7", "/portal")
	defer removeFakeClient(b, admin)
	defer removeFakeClient(b, portal)

	b.ForPanel("/admin").RecordChanged("invoice-form", "12")
	if _, ok := drainWithTimeout(admin, 100*time.Millisecond); !ok {
		t.Error("the admin panel's stream missed its own record change")
	}
	if msg, ok := drainWithTimeout(portal, 50*time.Millisecond); ok {
		t.Errorf("the portal's stream received the admin panel's record change: %s", msg)
	}

	b.ForPanel("/admin").SendToUser("7", "notify", "admin only")
	if _, ok := drainWithTimeout(admin, 100*time.Millisecond); !ok {
		t.Error("the admin panel's stream missed a message sent to its user")
	}
	if msg, ok := drainWithTimeout(portal, 50*time.Millisecond); ok {
		t.Errorf("a message sent through the admin panel reached the user's portal stream: %s", msg)
	}

	b.Broadcast("maintenance", nil)
	for name, ch := range map[string]chan string{"admin": admin, "portal": portal} {
		if _, ok := drainWithTimeout(ch, 100*time.Millisecond); !ok {
			t.Errorf("the %s stream missed an unscoped broadcast", name)
		}
	}

	if b.ForPanel("") != b {
		t.Error("ForPanel(\"\") should return the broker itself")
	}
}
