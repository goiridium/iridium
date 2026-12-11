package sse

import (
	"encoding/json"
	"slices"
	"sync"
	"testing"
	"time"
)

// relayed records what Relay gives it.
type relayed struct {
	mu        sync.Mutex
	envelopes []Envelope
}

func (r *relayed) add(e Envelope) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.envelopes = append(r.envelopes, e)
}

func (r *relayed) all() []Envelope {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.envelopes)
}

// Every message the broker sends goes to the relay with its targets, so
// another process can send it to its own streams.
func TestRelayCarriesEveryMessageWithItsTargets(t *testing.T) {
	b := NewBroker().Start()
	var got relayed
	b.Relay(got.add)

	b.Broadcast("maintenance", "tonight")
	b.SendToUser("7", "notify", "hello")
	b.SendToSession("anon-1", "notify", "hi")
	b.ForPanel("/admin").UpdateByFEID("posts")

	session := "anon-1"
	want := []Envelope{
		{Content: `{"type":"maintenance","payload":"tonight"}`},
		{Content: `{"type":"notify","payload":"hello"}`, UserID: "7"},
		{Content: `{"type":"notify","payload":"hi"}`, SessionID: &session},
		{Content: `{"type":"sync-posts","payload":null}`, Key: "sync-posts", Panel: "/admin"},
	}
	envelopes := got.all()
	if len(envelopes) != len(want) {
		t.Fatalf("relayed %d messages, want %d: %+v", len(envelopes), len(want), envelopes)
	}
	for i, w := range want {
		e := envelopes[i]
		if e.Content != w.Content || e.UserID != w.UserID || e.Panel != w.Panel ||
			(w.SessionID == nil) != (e.SessionID == nil) || (w.SessionID != nil && *e.SessionID != *w.SessionID) ||
			(w.Key != "" && e.Key != w.Key) || e.Key == "" {
			t.Errorf("message %d relayed as %+v, want %+v", i, e, w)
		}
	}

	// An envelope survives JSON, as a relay stores it.
	raw, err := json.Marshal(envelopes[2])
	if err != nil {
		t.Fatal(err)
	}
	var back Envelope
	if err := json.Unmarshal(raw, &back); err != nil || back.SessionID == nil || *back.SessionID != session {
		t.Errorf("an envelope through JSON: %+v (%v)", back, err)
	}

	b.Relay(nil)
	b.Broadcast("after", nil)
	if n := len(got.all()); n != len(want) {
		t.Errorf("Relay(nil) kept relaying: %d messages", n)
	}
}

// A delivered message reaches the streams it targets, as it would in the
// process that sent it, and isn't relayed again.
func TestDeliverSendsToTheTargetedStreamsOnly(t *testing.T) {
	b := NewBroker().Start()
	var got relayed
	b.Relay(got.add)
	admin := addPanelClient(b, "7", "/admin")
	portal := addPanelClient(b, "7", "/portal")
	other := addPanelClient(b, "8", "/admin")
	defer removeFakeClient(b, admin)
	defer removeFakeClient(b, portal)
	defer removeFakeClient(b, other)

	b.Deliver(Envelope{Content: `{"type":"notify","payload":"for 7"}`, UserID: "7", Panel: "/admin"})
	if msg, ok := drainWithTimeout(admin, 100*time.Millisecond); !ok || msg != `{"type":"notify","payload":"for 7"}` {
		t.Errorf("the targeted stream got %q (%v)", msg, ok)
	}
	for name, ch := range map[string]chan string{"another panel's": portal, "another user's": other} {
		if msg, ok := drainWithTimeout(ch, 50*time.Millisecond); ok {
			t.Errorf("%s stream got %q", name, msg)
		}
	}
	if envelopes := got.all(); len(envelopes) != 0 {
		t.Errorf("Deliver relayed %+v", envelopes)
	}
}

// Messages that coalesce with no other keep apart when delivered, though
// their keys came from another process.
func TestDeliveredMessagesKeepTheirOwnKeys(t *testing.T) {
	b := NewBroker().Start()
	queue := newClientQueue()
	ch := make(chan string, ClientMessageBufferSize)
	b.NewClients <- clientConnection{Channel: ch, UserID: "7", Authorized: true, queue: queue}
	defer removeFakeClient(b, ch)

	b.Deliver(Envelope{Content: `{"type":"notify","payload":"one"}`, Key: "\x001", UserID: "7"})
	b.Deliver(Envelope{Content: `{"type":"notify","payload":"two"}`, Key: "\x001", UserID: "7"})
	b.Deliver(Envelope{Content: `{"type":"sync-posts","payload":null}`, Key: "sync-posts"})
	b.Deliver(Envelope{Content: `{"type":"sync-posts","payload":null}`, Key: "sync-posts"})
	time.Sleep(30 * time.Millisecond)
	if messages := queue.take(); len(messages) != 3 {
		t.Errorf("queued %d messages, want both notices and one refresh: %q", len(messages), messages)
	}
}

// Resync reaches every stream, signed in or not.
func TestResyncAsksEveryStreamToRefresh(t *testing.T) {
	b := NewBroker().Start()
	signedIn := addPanelClient(b, "7", "/admin")
	anonymous := make(chan string, ClientMessageBufferSize)
	b.NewClients <- clientConnection{Channel: anonymous, SessionID: "anon-1"}
	defer removeFakeClient(b, signedIn)
	defer removeFakeClient(b, anonymous)

	b.Resync()
	for name, ch := range map[string]chan string{"signed-in": signedIn, "anonymous": anonymous} {
		if msg, ok := drainWithTimeout(ch, 100*time.Millisecond); !ok || msg != resyncMessage {
			t.Errorf("the %s stream got %q (%v), want the resync", name, msg, ok)
		}
	}
}

// A relay that panics doesn't fail the send: the message still reaches this
// process's streams.
func TestAPanickingRelayDoesntStopTheMessage(t *testing.T) {
	b := NewBroker().Start()
	b.Relay(func(Envelope) { panic("relay is down") })
	client := addPanelClient(b, "7", "/admin")
	defer removeFakeClient(b, client)

	b.SendToUser("7", "notify", "still here")
	if _, ok := drainWithTimeout(client, 100*time.Millisecond); !ok {
		t.Error("the message didn't reach the stream")
	}
}
