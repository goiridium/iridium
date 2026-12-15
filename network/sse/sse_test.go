package sse

import (
	"encoding/json"
	"testing"
	"time"
)

// drainWithTimeout reads one message from ch within d, returns ("", false) on timeout.
func drainWithTimeout(ch chan string, d time.Duration) (string, bool) {
	select {
	case msg := <-ch:
		return msg, true
	case <-time.After(d):
		return "", false
	}
}

// fakeAdvisorySource is a minimal FormAdvisorySource for tests.
type fakeAdvisorySource struct {
	recordID   string
	instanceID string
}

func (f fakeAdvisorySource) GetRecordID() string { return f.recordID }

func (f fakeAdvisorySource) RecordInstanceID() string { return f.instanceID }

// -----------------------------------------------------------------------
// NewBroker / NoAuth
// -----------------------------------------------------------------------

func TestNewBroker_Defaults(t *testing.T) {
	b := NewBroker()
	if b == nil {
		t.Fatal("NewBroker returned nil")
	}
	if !b.RequiresAuth {
		t.Error("expected RequiresAuth=true by default")
	}
	if b.Clients == nil {
		t.Error("Clients map should be initialised")
	}
}

// A broker's loop ran for as long as the process did, after its server had
// shut down: it ends with the broker now.
func TestCloseEndsTheBrokersLoop(t *testing.T) {
	b := NewBroker()
	ended := make(chan struct{})
	go func() {
		b.listen()
		close(ended)
	}()
	b.Close()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the broker's loop still runs after Close")
	}
}

func TestBroker_NoAuth(t *testing.T) {
	b := NewBroker()
	ret := b.NoAuth()
	if b.RequiresAuth {
		t.Error("NoAuth should set RequiresAuth=false")
	}
	if ret != b {
		t.Error("NoAuth should return the same broker (fluent)")
	}
}

// -----------------------------------------------------------------------
// send / routing helpers (unit test broker internals via listen loop)
// -----------------------------------------------------------------------

func startedBroker(t *testing.T) *Broker {
	t.Helper()
	b := NewBroker().NoAuth().Start()
	t.Cleanup(func() {
		// flush the notifier to stop the listen goroutine from blocking on close
	})
	return b
}

// addFakeClient registers a channel as a client and returns it.
func addFakeClient(b *Broker, userID string, sessionID string) chan string {
	ch := make(chan string, ClientMessageBufferSize)
	b.NewClients <- clientConnection{
		Channel:   ch,
		UserID:    userID,
		SessionID: sessionID,
	}
	time.Sleep(10 * time.Millisecond) // let listen() process the registration
	return ch
}

func removeFakeClient(b *Broker, ch chan string) {
	b.ClosingClients <- ch
	time.Sleep(10 * time.Millisecond)
}

// -----------------------------------------------------------------------
// Broadcast
// -----------------------------------------------------------------------

func TestBroadcast_SendsToAllClients(t *testing.T) {
	b := startedBroker(t)

	ch1 := addFakeClient(b, "1", "s1")
	ch2 := addFakeClient(b, "2", "s2")
	defer removeFakeClient(b, ch1)
	defer removeFakeClient(b, ch2)

	b.Broadcast("test-event", map[string]string{"hello": "world"})
	time.Sleep(20 * time.Millisecond)

	for _, ch := range []chan string{ch1, ch2} {
		msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
		if !ok {
			t.Error("expected broadcast message but got none")
			continue
		}
		var sm StreamMessage
		if err := json.Unmarshal([]byte(msg), &sm); err != nil {
			t.Errorf("broadcast message is not valid JSON: %v", err)
		}
		if sm.Type != "test-event" {
			t.Errorf("expected type=test-event, got %q", sm.Type)
		}
	}
}

func TestBroadcast_EmptyClients_NoBlock(t *testing.T) {
	b := startedBroker(t)
	// Should not block or panic when there are no clients
	done := make(chan struct{})
	go func() {
		b.Broadcast("ping", nil)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Error("Broadcast blocked with no clients")
	}
}

// -----------------------------------------------------------------------
// SendToSession
// -----------------------------------------------------------------------

func TestSendToSession_DeliverToMatchingSession(t *testing.T) {
	b := startedBroker(t)

	target := addFakeClient(b, "", "session-abc")
	other := addFakeClient(b, "", "session-xyz")
	defer removeFakeClient(b, target)
	defer removeFakeClient(b, other)

	b.SendToSession("session-abc", "ping", "pong")
	time.Sleep(20 * time.Millisecond)

	if _, ok := drainWithTimeout(target, 100*time.Millisecond); !ok {
		t.Error("expected message for matching session, got none")
	}
	if msg, ok := drainWithTimeout(other, 50*time.Millisecond); ok {
		t.Errorf("non-matching session should not receive message, got: %s", msg)
	}
}

func TestSendToSession_EmptySessionID_Noop(t *testing.T) {
	b := startedBroker(t)
	ch := addFakeClient(b, "", "")
	defer removeFakeClient(b, ch)

	// Empty session id should be a no-op (function returns early)
	b.SendToSession("", "event", nil)
	time.Sleep(20 * time.Millisecond)

	if msg, ok := drainWithTimeout(ch, 50*time.Millisecond); ok {
		t.Errorf("empty sessionID should be a no-op, got: %s", msg)
	}
}

// -----------------------------------------------------------------------
// SendToUser
// -----------------------------------------------------------------------

func TestSendToUser_DeliverToMatchingUser(t *testing.T) {
	b := startedBroker(t)

	target := addFakeClient(b, "42", "")
	other := addFakeClient(b, "99", "")
	defer removeFakeClient(b, target)
	defer removeFakeClient(b, other)

	b.SendToUser("42", "user-event", "payload")
	time.Sleep(20 * time.Millisecond)

	if _, ok := drainWithTimeout(target, 100*time.Millisecond); !ok {
		t.Error("expected message for matching user, got none")
	}
	if msg, ok := drainWithTimeout(other, 50*time.Millisecond); ok {
		t.Errorf("non-matching user should not receive message, got: %s", msg)
	}
}

func TestSendToUser_ZeroUserID_Noop(t *testing.T) {
	b := startedBroker(t)
	ch := addFakeClient(b, "", "")
	defer removeFakeClient(b, ch)

	b.SendToUser("0", "event", nil)
	time.Sleep(20 * time.Millisecond)

	if msg, ok := drainWithTimeout(ch, 50*time.Millisecond); ok {
		t.Errorf("userID=0 should be a no-op, got: %s", msg)
	}
}

// -----------------------------------------------------------------------
// UpdateByFEID
// -----------------------------------------------------------------------

func TestUpdateByFEID_BroadcastsSyncEvent(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	feID := "iridium-abc123"
	b.UpdateByFEID(feID)
	time.Sleep(20 * time.Millisecond)

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected UpdateByFEID broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	expected := "sync-" + feID
	if sm.Type != expected {
		t.Errorf("expected event type %q, got %q", expected, sm.Type)
	}
}

func TestBroadcastEventByFEIDPrefix(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.BroadcastEventByFEIDPrefix("events-", "invalidate-selection", map[string]string{"id": "42"})
	time.Sleep(20 * time.Millisecond)

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected prefix event broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if sm.Type != feEventPrefixEvent {
		t.Fatalf("expected event type %q, got %q", feEventPrefixEvent, sm.Type)
	}

	payload, ok := sm.Payload.(map[string]any)
	if !ok {
		t.Fatalf("expected object payload, got %T", sm.Payload)
	}
	if payload["prefix"] != "events-" || payload["eventName"] != "invalidate-selection" {
		t.Fatalf("unexpected prefix event payload: %#v", payload)
	}
}

func TestRecordChangedBroadcastsAdvisoryFormEvent(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.RecordChanged("customer-form", "42")

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected record changed broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if sm.Type != "record-changed-customer-form" {
		t.Fatalf("unexpected event type %q", sm.Type)
	}

	payload, ok := sm.Payload.(map[string]any)
	if !ok {
		t.Fatalf("expected object payload, got %T", sm.Payload)
	}
	if payload["recordId"] != "42" {
		t.Fatalf("unexpected record id: %#v", payload)
	}
	if changedAt, ok := payload["changedAt"].(float64); !ok || changedAt <= 0 {
		t.Fatalf("expected a positive changedAt value, got %#v", payload["changedAt"])
	}
	if _, exists := payload["originInstance"]; exists {
		t.Fatalf("background record change should omit the origin: %#v", payload)
	}
}

func TestRecordChangedFromFormIncludesSanitizedOrigin(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.RecordChangedFromForm("customer-form", "42", "instance<script>")

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected record changed broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	payload := sm.Payload.(map[string]any)
	if payload["originInstance"] != "instancescript" {
		t.Fatalf("unexpected sanitized origin: %#v", payload["originInstance"])
	}
}

func TestRecordInvalidFromFormIncludesSanitizedOrigin(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.RecordInvalidFromForm(fakeAdvisorySource{recordID: "42", instanceID: "instance<script>"}, "customer-form", RecordAdvisory{Url: "/customers/42"})

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected record invalid broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if sm.Type != "record-invalid-customer-form" {
		t.Fatalf("unexpected event type %q", sm.Type)
	}
	payload := sm.Payload.(map[string]any)
	if payload["originInstance"] != "instancescript" {
		t.Fatalf("unexpected sanitized origin: %#v", payload["originInstance"])
	}
	if payload["url"] != "/customers/42" {
		t.Fatalf("expected redirect url in payload, got %#v", payload)
	}
}

func TestRecordDeletedBroadcastsAdvisoryFormEvent(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.RecordDeleted("customer-form", "42")

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected record deleted broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if sm.Type != "record-deleted-customer-form" {
		t.Fatalf("unexpected event type %q", sm.Type)
	}

	payload, ok := sm.Payload.(map[string]any)
	if !ok {
		t.Fatalf("expected object payload, got %T", sm.Payload)
	}
	if payload["recordId"] != "42" {
		t.Fatalf("unexpected record id: %#v", payload)
	}
	if changedAt, ok := payload["changedAt"].(float64); !ok || changedAt <= 0 {
		t.Fatalf("expected a positive changedAt value, got %#v", payload["changedAt"])
	}
}

func TestRecordInvalidBroadcastsAdvisoryFormEvent(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.RecordInvalid("customer-form", "42", RecordAdvisory{Url: "/customers/42"})

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected record invalid broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if sm.Type != "record-invalid-customer-form" {
		t.Fatalf("unexpected event type %q", sm.Type)
	}

	payload, ok := sm.Payload.(map[string]any)
	if !ok {
		t.Fatalf("expected object payload, got %T", sm.Payload)
	}
	if payload["recordId"] != "42" {
		t.Fatalf("unexpected record id: %#v", payload)
	}
	if payload["url"] != "/customers/42" {
		t.Fatalf("expected redirect url in payload, got %#v", payload)
	}
	if changedAt, ok := payload["changedAt"].(float64); !ok || changedAt <= 0 {
		t.Fatalf("expected a positive changedAt value, got %#v", payload["changedAt"])
	}
	if _, exists := payload["originInstance"]; exists {
		t.Fatalf("background record invalid should omit the origin: %#v", payload)
	}
}

func TestRecordInvalidOmitsEmptyRedirectURL(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.RecordInvalid("customer-form", "42")

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected record invalid broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	payload := sm.Payload.(map[string]any)
	if _, exists := payload["url"]; exists {
		t.Fatalf("empty url should be omitted: %#v", payload)
	}
}

func TestRecordAdvisoryCarriesTitleAndMessage(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.RecordChanged("customer-form", "42", RecordAdvisory{
		Title:   "Price changed",
		Message: "The price was updated by an import job.",
	})

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected record changed broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	payload := sm.Payload.(map[string]any)
	if payload["title"] != "Price changed" || payload["message"] != "The price was updated by an import job." {
		t.Fatalf("expected advisory title/message in payload, got %#v", payload)
	}
}

func TestRecordAdvisoryOmitsEmptyTitleAndMessage(t *testing.T) {
	b := startedBroker(t)

	ch := addFakeClient(b, "", "sess")
	defer removeFakeClient(b, ch)

	b.RecordChanged("customer-form", "42")

	msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
	if !ok {
		t.Fatal("expected record changed broadcast, got none")
	}
	var sm StreamMessage
	if err := json.Unmarshal([]byte(msg), &sm); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	payload := sm.Payload.(map[string]any)
	for _, key := range []string{"title", "message", "url"} {
		if _, exists := payload[key]; exists {
			t.Fatalf("empty %q should be omitted, got %#v", key, payload)
		}
	}
}

func TestMassRecordEventsBroadcastWithoutARecordID(t *testing.T) {
	tests := []struct {
		name      string
		eventType string
		broadcast func(*Broker)
	}{
		{
			name:      "changed",
			eventType: "record-changed-customer-form",
			broadcast: func(b *Broker) { b.MassRecordsChanged("customer-form") },
		},
		{
			name:      "deleted",
			eventType: "record-deleted-customer-form",
			broadcast: func(b *Broker) { b.MassRecordsDeleted("customer-form") },
		},
		{
			name:      "invalid",
			eventType: "record-invalid-customer-form",
			broadcast: func(b *Broker) { b.MassRecordsInvalid("customer-form", RecordAdvisory{Url: "/customers"}) },
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b := startedBroker(t)
			ch := addFakeClient(b, "", "sess")
			defer removeFakeClient(b, ch)

			test.broadcast(b)

			msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
			if !ok {
				t.Fatal("expected mass record event, got none")
			}
			var sm StreamMessage
			if err := json.Unmarshal([]byte(msg), &sm); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if sm.Type != test.eventType {
				t.Fatalf("expected event type %q, got %q", test.eventType, sm.Type)
			}
			payload := sm.Payload.(map[string]any)
			if payload["allRecords"] != true {
				t.Fatalf("expected allRecords payload, got %#v", payload)
			}
			if _, exists := payload["recordId"]; exists {
				t.Fatalf("mass event must not include a record id: %#v", payload)
			}
		})
	}
}

func TestRecordEventsSupportFEIDPrefixes(t *testing.T) {
	tests := []struct {
		name       string
		eventName  string
		allRecords bool
		origin     string
		broadcast  func(*Broker)
	}{
		{
			name:      "single changed",
			eventName: "record-changed",
			broadcast: func(b *Broker) {
				b.RecordChangedByFEIDPrefix("customer-form-", "42")
			},
		},
		{
			name:      "form changed",
			eventName: "record-changed",
			origin:    "instance-a",
			broadcast: func(b *Broker) {
				b.RecordChangedFromFormByFEIDPrefix("customer-form-", "42", "instance-a")
			},
		},
		{
			name:      "single deleted",
			eventName: "record-deleted",
			broadcast: func(b *Broker) {
				b.RecordDeletedByFEIDPrefix("customer-form-", "42")
			},
		},
		{
			name:       "mass changed",
			eventName:  "record-changed",
			allRecords: true,
			broadcast: func(b *Broker) {
				b.MassRecordsChangedByFEIDPrefix("customer-form-")
			},
		},
		{
			name:       "mass deleted",
			eventName:  "record-deleted",
			allRecords: true,
			broadcast: func(b *Broker) {
				b.MassRecordsDeletedByFEIDPrefix("customer-form-")
			},
		},
		{
			name:      "single invalid",
			eventName: "record-invalid",
			broadcast: func(b *Broker) {
				b.RecordInvalidByFEIDPrefix("customer-form-", "42", RecordAdvisory{Url: "/customers/42"})
			},
		},
		{
			name:      "form invalid",
			eventName: "record-invalid",
			origin:    "instance-a",
			broadcast: func(b *Broker) {
				b.RecordInvalidFromFormByFEIDPrefix(fakeAdvisorySource{recordID: "42", instanceID: "instance-a"}, "customer-form-", RecordAdvisory{Url: "/customers/42"})
			},
		},
		{
			name:       "mass invalid",
			eventName:  "record-invalid",
			allRecords: true,
			broadcast: func(b *Broker) {
				b.MassRecordsInvalidByFEIDPrefix("customer-form-", RecordAdvisory{Url: "/customers"})
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b := startedBroker(t)
			ch := addFakeClient(b, "", "sess")
			defer removeFakeClient(b, ch)

			test.broadcast(b)

			msg, ok := drainWithTimeout(ch, 100*time.Millisecond)
			if !ok {
				t.Fatal("expected prefixed record event, got none")
			}
			var sm StreamMessage
			if err := json.Unmarshal([]byte(msg), &sm); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if sm.Type != feEventPrefixEvent {
				t.Fatalf("expected event type %q, got %q", feEventPrefixEvent, sm.Type)
			}
			payload := sm.Payload.(map[string]any)
			if payload["prefix"] != "customer-form-" || payload["eventName"] != test.eventName {
				t.Fatalf("unexpected prefix payload: %#v", payload)
			}
			detail := payload["detail"].(map[string]any)
			if test.allRecords {
				if detail["allRecords"] != true {
					t.Fatalf("expected allRecords detail, got %#v", detail)
				}
			} else if detail["recordId"] != "42" {
				t.Fatalf("expected record id detail, got %#v", detail)
			}
			if test.origin != "" && detail["originInstance"] != test.origin {
				t.Fatalf("expected origin %q, got %#v", test.origin, detail)
			}
		})
	}
}

// -----------------------------------------------------------------------
// StreamMessage JSON shape
// -----------------------------------------------------------------------

func TestStreamMessage_JSONShape(t *testing.T) {
	sm := StreamMessage{
		Type:    "notify",
		Payload: map[string]string{"msg": "hello"},
	}
	b, err := json.Marshal(sm)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if out["type"] != "notify" {
		t.Errorf("expected type=notify, got %v", out["type"])
	}
	if out["payload"] == nil {
		t.Error("expected non-nil payload")
	}
}
