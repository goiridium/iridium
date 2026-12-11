package sse

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/logger"
)

// Envelope is a message the broker sends, as a relay carries it between the
// processes that serve an app (see Relay).
type Envelope struct {
	// Content is the message as streams receive it (JSON).
	Content string `json:"content"`
	// Key is what the message coalesces under in a stream's queue: refresh
	// signals for the same component replace each other.
	Key string `json:"key"`
	// UserID, when not "", sends the message to that user's streams only.
	UserID string `json:"user_id,omitempty"`
	// SessionID, when set, sends it to that anonymous session's streams only.
	SessionID *string `json:"session_id,omitempty"`
	// Panel, when set, sends it to the streams opened in the panel mounted
	// at that path only (see ForPanel).
	Panel string `json:"panel,omitempty"`
}

// Relay has fn called with every message this process's broker sends, panel
// views included, so that a relay can carry it to the other processes that
// serve the app, which hand it to their broker's Deliver. A message sent in a
// process without streams (a queue worker, a command) then still reaches the
// browsers. fn runs on the sender's goroutine once the message is queued
// here, so it must not block; a panic in it is logged. Messages given to
// Deliver are never relayed again. A later call replaces fn, and nil stops
// relaying.
func (b *Broker) Relay(fn func(Envelope)) {
	if b == nil || b.relay == nil {
		return
	}
	if fn == nil {
		b.relay.Store(nil)
		return
	}
	b.relay.Store(&fn)
}

// relayed passes msg to the function Relay set, if any.
func (b *Broker) relayed(msg internalMessage) {
	if b.relay == nil {
		return
	}
	fn := b.relay.Load()
	if fn == nil {
		return
	}
	e := Envelope{Content: msg.Content, Key: msg.Key, SessionID: msg.TargetSessionID, Panel: msg.TargetPanel}
	if msg.TargetUserID != nil {
		e.UserID = *msg.TargetUserID
	}
	defer func() {
		if r := recover(); r != nil {
			logger.Error(fmt.Sprintf("[SSE] relay panicked: %v", r))
		}
	}()
	(*fn)(e)
}

// Deliver sends a message another process's broker sent (see Relay) to this
// process's streams, as that broker would have sent it to its own, without
// relaying it again.
func (b *Broker) Deliver(e Envelope) {
	if b == nil || e.Content == "" {
		return
	}
	key := e.Key
	if key == "" || strings.HasPrefix(key, "\x00") {
		// A message that coalesces with no other has a key unique to the
		// process that sent it: give it one unique here.
		key = "\x00" + strconv.FormatUint(uniqueMessageKey.Add(1), 10)
	}
	msg := internalMessage{Content: e.Content, Key: key, TargetSessionID: e.SessionID, TargetPanel: e.Panel}
	if e.UserID != "" {
		userID := e.UserID
		msg.TargetUserID = &userID
	}
	b.enqueue(msg, "relayed message")
}

// Resync asks every stream of this process to refresh what it shows, as the
// broker does when it drops a message. A relay calls it when it may have
// missed messages from other processes, such as after losing its connection.
func (b *Broker) Resync() {
	if b == nil {
		return
	}
	b.enqueue(internalMessage{resync: true}, ResyncEvent)
}
