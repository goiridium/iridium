package sse

import (
	"strings"
	"testing"
	"time"
)

func TestClientQueueCoalescesRefreshesAndKeepsOrder(t *testing.T) {
	queue := newClientQueue()
	queue.push("sync-a", "a1")
	queue.push("\x00note-1", "n1")
	queue.push("sync-a", "a2")
	queue.push("sync-b", "b1")
	queue.push("\x00note-2", "n2")
	got := strings.Join(queue.take(), ",")
	if got != "n1,a2,b1,n2" {
		t.Errorf("take = %s, want n1,a2,b1,n2", got)
	}
	if rest := queue.take(); len(rest) != 0 {
		t.Errorf("queue kept %v after take", rest)
	}
}

// Past the limit the queue can't know what the page missed, so it asks the
// page to refresh everything it shows instead of dropping events.
func TestAFullClientQueueBecomesOneResync(t *testing.T) {
	queue := newClientQueue()
	for i := range ClientQueueLimit + 5 {
		queue.push(messageKey("notify", i), "toast")
	}
	got := queue.take()
	if len(got) != 1 || got[0] != resyncMessage {
		t.Fatalf("take = %v, want one resync", got)
	}
	queue.push("sync-a", "a1")
	if got := queue.take(); len(got) != 1 || got[0] != "a1" {
		t.Errorf("after the resync the queue delivers normally, got %v", got)
	}
}

// A stream asked to end gets that message whatever else is waiting, and
// nothing after it: the page's next stream catches up with the rest.
func TestAReconnectIsTheLastMessageOfAQueue(t *testing.T) {
	for name, waiting := range map[string]int{"a few messages": 3, "a full queue": ClientQueueLimit + 5} {
		queue := newClientQueue()
		for i := range waiting {
			queue.push(messageKey("notify", i), "toast")
		}
		queue.push(messageKey(ReconnectEvent, nil), reconnectMessage)
		for i := range ClientQueueLimit + 5 {
			queue.push(messageKey("notify", i), "toast")
		}
		if got := queue.take(); len(got) != 1 || got[0] != reconnectMessage {
			t.Errorf("after %s: take = %v, want the reconnect alone", name, got)
		}
	}
}

func TestMessageKeys(t *testing.T) {
	record := func(id, origin string) RecordEventPayload {
		return RecordEventPayload{RecordID: id, OriginInstance: origin, ChangedAt: time.Now().UnixMicro()}
	}
	same := [][2]string{
		{messageKey("sync-cities", nil), messageKey("sync-cities", nil)},
		{messageKey(NotificationsChangedEvent, nil), messageKey(NotificationsChangedEvent, nil)},
		{messageKey(feSyncPrefixEvent, map[string]string{"prefix": "event-"}), messageKey(feSyncPrefixEvent, map[string]string{"prefix": "event-"})},
		{messageKey("record-changed-form", record("7", "")), messageKey("record-changed-form", record("7", ""))},
	}
	for _, pair := range same {
		if pair[0] != pair[1] {
			t.Errorf("keys differ: %q, %q", pair[0], pair[1])
		}
	}
	different := [][2]string{
		{messageKey("notify", "a"), messageKey("notify", "a")},
		{messageKey("custom", 1), messageKey("custom", 1)},
		{messageKey("sync-cities", nil), messageKey("sync-orders", nil)},
		{messageKey(feSyncPrefixEvent, map[string]string{"prefix": "a-"}), messageKey(feSyncPrefixEvent, map[string]string{"prefix": "b-"})},
		{messageKey("record-changed-form", record("7", "")), messageKey("record-changed-form", record("8", ""))},
		{messageKey("record-changed-form", record("7", "copy-1")), messageKey("record-changed-form", record("7", "copy-2"))},
		{
			messageKey(feEventPrefixEvent, feEventPrefixPayload("event-", "record-changed", record("7", ""))),
			messageKey(feEventPrefixEvent, feEventPrefixPayload("event-", "record-invalid", record("7", ""))),
		},
	}
	for _, pair := range different {
		if pair[0] == pair[1] {
			t.Errorf("keys should differ: %q", pair[0])
		}
	}
}

// Messages the Notifier had no room for are gone; every stream is asked to
// resync so none is left showing stale data.
func TestADroppedMessageMakesEveryStreamResync(t *testing.T) {
	broker := NewBroker().NoAuth()
	queue := newClientQueue()
	broker.Clients[make(chan string)] = clientConnection{queue: queue, Authorized: true}
	for range NotifierBufferSize + 3 {
		broker.Broadcast("sync-cities", nil)
	}
	broker.Start()

	deadline := time.After(2 * time.Second)
	var got []string
	for len(got) < 2 {
		select {
		case <-queue.ready:
			got = append(got, queue.take()...)
		case <-deadline:
			t.Fatalf("got %v, want the table's refresh and a resync", got)
		}
	}
	if !strings.Contains(strings.Join(got, "\n"), ResyncEvent) {
		t.Errorf("no resync after a dropped message: %v", got)
	}
}

// A coalesced message kept the position of its first copy, so for one record
// "changed, deleted, changed" arrived as changed (the newest) then deleted:
// the page ended on "deleted" though the record had changed since.
func TestACoalescedMessageArrivesAfterWhatCameBeforeIt(t *testing.T) {
	record := RecordEventPayload{RecordID: "7"}
	queue := newClientQueue()
	queue.push(messageKey("record-changed-form", record), "changed-1")
	queue.push(messageKey("record-deleted-form", record), "deleted")
	queue.push(messageKey("record-changed-form", record), "changed-2")
	if got := strings.Join(queue.take(), ","); got != "deleted,changed-2" {
		t.Errorf("take = %s, want deleted,changed-2", got)
	}
}
