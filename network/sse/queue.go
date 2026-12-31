package sse

import (
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// ClientQueueLimit bounds a stream's pending messages. Past it, the pending
// messages are replaced by one resync message, which makes the page refresh
// what it shows.
const ClientQueueLimit = 128

// ResyncEvent asks a page to refresh every live component it shows. The
// broker sends it in place of messages it could not deliver, so the page
// still ends up with the current state.
const ResyncEvent = "iridium-resync"

var resyncMessage = `{"type":"` + ResyncEvent + `","payload":null}`

// clientQueue holds a stream's pending messages. A refresh signal replaces a
// pending one with the same key (only the newest state matters), so a burst
// of refreshes for one table is sent once instead of filling the buffer and
// dropping later, different events.
type clientQueue struct {
	mu       sync.Mutex
	order    []string
	pending  map[string]string
	overflow bool
	ready    chan struct{}
}

func newClientQueue() *clientQueue {
	return &clientQueue{pending: make(map[string]string), ready: make(chan struct{}, 1)}
}

func (q *clientQueue) push(key, content string) {
	q.mu.Lock()
	switch {
	case q.has(ReconnectEvent):
		// The stream ends with it, and the page's next stream catches up.
	case key == ReconnectEvent:
		q.order = append(q.order[:0], key)
		clear(q.pending)
		q.pending[key] = reconnectMessage
		q.overflow = false
	case q.overflow:
		// A resync is already pending; it covers this message too.
	case q.has(key):
		// The newest copy goes after whatever arrived since the first, so
		// "changed" after "deleted" for one record still arrives last.
		q.pending[key] = content
		q.moveToEnd(key)
	case len(q.order) >= ClientQueueLimit:
		q.order = q.order[:0]
		clear(q.pending)
		q.overflow = true
	default:
		q.order = append(q.order, key)
		q.pending[key] = content
	}
	q.mu.Unlock()
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

func (q *clientQueue) moveToEnd(key string) {
	for index, queued := range q.order {
		if queued == key {
			q.order = append(append(q.order[:index:index], q.order[index+1:]...), key)
			return
		}
	}
}

func (q *clientQueue) has(key string) bool {
	_, ok := q.pending[key]
	return ok
}

// take returns the pending messages in arrival order and empties the queue.
func (q *clientQueue) take() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.overflow {
		q.overflow = false
		return []string{resyncMessage}
	}
	messages := make([]string, 0, len(q.order))
	for _, key := range q.order {
		messages = append(messages, q.pending[key])
	}
	q.order = q.order[:0]
	clear(q.pending)
	return messages
}

// NotificationsChangedEvent asks a user's pages to show the bell's count and the
// persisted notifications again.
const NotificationsChangedEvent = "persisted-notifications-changed"

var uniqueMessageKey atomic.Uint64

// messageKey is the key a message coalesces under. Refresh signals carry no
// state of their own, so the newest one for a component (or a record)
// replaces a pending one; every other message is kept.
func messageKey(eventName string, payload any) string {
	switch {
	case strings.HasPrefix(eventName, "sync-"), eventName == NotificationsChangedEvent,
		eventName == ResyncEvent, eventName == ReconnectEvent:
		return eventName
	case eventName == feSyncPrefixEvent:
		if p, ok := payload.(map[string]string); ok {
			return eventName + "\x00" + p["prefix"]
		}
	case eventName == feEventPrefixEvent:
		if p, ok := payload.(map[string]any); ok {
			if record, ok := p["detail"].(RecordEventPayload); ok {
				prefix, _ := p["prefix"].(string)
				name, _ := p["eventName"].(string)
				return eventName + "\x00" + prefix + "\x00" + name + "\x00" + recordKey(record)
			}
		}
	case strings.HasPrefix(eventName, recordChangedEventPrefix),
		strings.HasPrefix(eventName, recordDeletedEventPrefix),
		strings.HasPrefix(eventName, recordInvalidEventPrefix):
		if record, ok := payload.(RecordEventPayload); ok {
			return eventName + "\x00" + recordKey(record)
		}
	}
	return "\x00" + strconv.FormatUint(uniqueMessageKey.Add(1), 10)
}

// recordKey identifies what a record event is about. Events from different
// form copies stay apart, since each copy ignores its own.
func recordKey(record RecordEventPayload) string {
	if record.AllRecords {
		return "*\x00" + record.OriginInstance
	}
	return record.RecordID + "\x00" + record.OriginInstance
}
