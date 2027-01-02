package sse

import (
	stdcontext "context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	iridiumid "github.com/goiridium/iridium/core/iridium/id"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
)

// StreamMessage defines the JSON structure expected by sse.js. It accepts any payload (that json serializable) + a event type.
// For example, notify will trigger a user's alpine.js notification handler to display a notification.
type StreamMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

// internalMessage wraps the content with a target for the dispatcher
type internalMessage struct {
	Content         string  // The JSON string to send
	Key             string  // What the message coalesces under (see messageKey)
	TargetUserID    *string // Target specific Logged In User
	TargetSessionID *string // Target specific Anonymous Session
	TargetPanel     string  // Only connections opened in this panel ("" for any)
	// resync asks every stream to refresh what it shows (see Resync).
	resync bool
}

type Broker struct {
	// Channels
	Notifier       chan internalMessage
	NewClients     chan clientConnection
	ClosingClients chan chan string

	// Clients maps clients to their user id
	Clients map[chan string]clientConnection
	// RequiresAuth restricts broadcasts to connections marked as authorized
	// via WithAuthorized (panels do this for requests that pass their auth
	// middleware). Unauthorized connections still receive events targeted at
	// their own user or anonymous session. NoAuth disables the restriction.
	RequiresAuth bool

	// panel scopes what this broker value sends (see ForPanel).
	panel string
	// closed ends every stream when closed (see Close). The broker's panel
	// views share it.
	closed *closeSignal
	// dropped is set when a message could not be queued (the Notifier was
	// full); the loop then asks every stream to resync. Shared by panel views.
	dropped *atomic.Bool
	// streams counts the open streams against the app's limits
	// (config.Streams). Shared by panel views.
	streams *streamCounter
	// relay is what Relay set, called with every message sent here. Shared
	// by panel views.
	relay *atomic.Pointer[func(Envelope)]
	// recent is what the loop remembers for a page's first stream.
	recent *recentSignals
}

type closeSignal struct {
	once sync.Once
	ch   chan struct{}
}

type clientConnection struct {
	Channel   chan string
	UserID    string
	SessionID string
	// Authorized reports whether the connection passed the panel's auth
	// middleware and may therefore receive broadcasts.
	Authorized bool
	// PanelPath is the path of the panel the stream was opened in, "" when
	// it was not opened through a panel.
	PanelPath string
	// queue holds the stream's pending messages (ServeHTTP's streams). A
	// connection without one gets messages on Channel, dropped when full.
	queue *clientQueue
	// since is when the page of a first stream was requested (SinceParam),
	// the zero time for a page's later streams.
	since time.Time
}

type authorizedKey struct{}

// WithAuthorized marks the request as having passed the panel's
// authentication/authorization middleware, allowing the resulting SSE
// connection to receive broadcasts when RequiresAuth is set.
func WithAuthorized(r *http.Request) *http.Request {
	return r.WithContext(stdcontext.WithValue(r.Context(), authorizedKey{}, true))
}

func isAuthorized(r *http.Request) bool {
	authorized, _ := r.Context().Value(authorizedKey{}).(bool)
	return authorized
}

// ReconnectEvent asks a page to open its stream again. A stream sends it, and
// then ends, once the check WithRecheck gave it fails, or when the event is
// sent to it (SendToSession, as the CSRF middleware does when the browser's
// user changes); the page's new stream is authorized afresh, with the cookies
// the browser has by then.
const ReconnectEvent = "iridium-reconnect"

var reconnectMessage = `{"type":"` + ReconnectEvent + `","payload":null}`

// HeartbeatEvent is what a stream says every heartbeatInterval. A connection
// can die without being closed (a proxy or a VPN that forgets it), and a
// browser goes on showing it as open: a page that hears nothing for longer
// opens its stream again.
const HeartbeatEvent = "iridium-heartbeat"

var heartbeatMessage = `{"type":"` + HeartbeatEvent + `","payload":null}`

// heartbeatInterval leaves room for two heartbeats and a half in the silence
// the browser waits out (sse.js).
var heartbeatInterval = 30 * time.Second

type recheckKey struct{}

// WithRecheck gives the stream for r a check to run every Streams.Recheck of
// the app's config (a minute by default): once it returns false, the stream
// sends ReconnectEvent and ends. A stream lasts as long as its tab is open,
// so panels use it to authorize the stream again: one opened before the
// session expired, or before the user lost access to the panel, would
// otherwise keep receiving the panel's broadcasts and the user's messages.
func WithRecheck(r *http.Request, check func() bool) *http.Request {
	return r.WithContext(stdcontext.WithValue(r.Context(), recheckKey{}, check))
}

func recheckFor(r *http.Request) func() bool {
	check, _ := r.Context().Value(recheckKey{}).(func() bool)
	return check
}

const ClientMessageBufferSize = 20

// NotifierBufferSize bounds the messages waiting for the broker loop. A
// message that doesn't fit is dropped and every stream is asked to resync.
const NotifierBufferSize = 256

// NewBroker returns a broker, which sends nothing until Start runs its loop.
// An app has one, which its panels share (the app's Broker); a panel served
// without an app makes its own.
func NewBroker() *Broker {
	return &Broker{
		Notifier:       make(chan internalMessage, NotifierBufferSize), // Buffered to prevent blocking
		NewClients:     make(chan clientConnection),
		ClosingClients: make(chan chan string),
		Clients:        make(map[chan string]clientConnection),
		RequiresAuth:   true,
		closed:         &closeSignal{ch: make(chan struct{})},
		dropped:        &atomic.Bool{},
		streams:        newStreamCounter(),
		relay:          &atomic.Pointer[func(Envelope)]{},
		recent:         &recentSignals{gap: time.Now()},
	}
}

// Close ends every open stream and the broker's loop, and refuses new
// streams. A browser keeps its stream open for as long as the tab is, so
// without this a server shutdown waits out its whole drain timeout whenever a
// tab is open. Iridium's Serve calls it when the server shuts down.
func (b *Broker) Close() {
	if b == nil || b.closed == nil {
		return
	}
	b.closed.once.Do(func() { close(b.closed.ch) })
}

// closing is closed once Close has been called (nil, which never fires, for a
// broker not made by NewBroker).
func (b *Broker) closing() <-chan struct{} {
	if b == nil || b.closed == nil {
		return nil
	}
	return b.closed.ch
}

// NoAuth delivers broadcasts to every connection, including anonymous ones.
// The app's panels share its broker, so this applies to all of them: every
// panel's unscoped broadcasts reach anonymous connections, the login page's
// included. A panel without auth middleware does not need it, since its
// connections already count as authorized.
func (b *Broker) NoAuth() *Broker {
	b.RequiresAuth = false
	return b
}

// ForPanel returns a view of the broker whose messages reach only streams
// opened in the panel mounted at panelPath (for example "/admin"). The app's
// panels share its broker, so an event about one panel's data (a record
// change, a table refresh) should go through the panel's view: otherwise the
// users of every other panel receive it too. An empty panelPath returns b.
func (b *Broker) ForPanel(panelPath string) *Broker {
	if b == nil || panelPath == "" {
		return b
	}
	scoped := *b
	scoped.panel = panelPath
	return &scoped
}

// Start runs the broker's loop in a goroutine, until Close; call it once.
// The loop is self-restarting: a panic in the dispatch path is logged and
// the loop resumes, so a single bad message does not take SSE down for the
// entire process.
func (b *Broker) Start() *Broker {
	go func() {
		for {
			if crashed := b.runListen(); !crashed {
				return
			}
		}
	}()
	return b
}

// runListen runs the broker event loop. Returns true if it exited due to a
// panic (Start will relaunch it), false on graceful termination.
func (b *Broker) runListen() (crashed bool) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error(fmt.Sprintf("[SSE] broker panic: %v", r))
			crashed = true
		}
	}()
	b.listen()
	return false
}

func (b *Broker) listen() {
	for {
		select {
		case <-b.closing():
			return

		case s := <-b.NewClients:
			b.Clients[s.Channel] = s
			b.catchUp(s)
			// Not the anonymous ID itself: whoever has it receives that
			// browser's toasts.
			logger.Debug(fmt.Sprintf("[SSE] New client (User: %q, Anonymous session: %t, Authorized: %t)", s.UserID, s.SessionID != "", s.Authorized))

		case s := <-b.ClosingClients:
			delete(b.Clients, s)
			logger.Debug("[SSE] Closing client connection")

		case msg := <-b.Notifier:
			if msg.resync {
				b.resyncStreams()
				continue
			}
			b.recent.note(msg)
			for _, clientInfo := range b.Clients {
				if b.reaches(msg, clientInfo) {
					clientInfo.deliver(msg.Key, msg.Content)
				}
			}
			if b.dropped != nil && b.dropped.Swap(false) {
				b.resyncStreams()
			}
		}
	}
}

// reaches reports whether msg is for client's stream.
func (b *Broker) reaches(msg internalMessage, client clientConnection) bool {
	switch {
	case msg.TargetPanel != "" && msg.TargetPanel != client.PanelPath:
		// Sent through a panel's view: other panels' streams skip it.
		return false
	case msg.TargetUserID == nil && msg.TargetSessionID == nil:
		// 1. Broadcast (No specific targets). Broadcasts carry panel-wide
		// data, so only authorized connections get them.
		return client.Authorized || !b.RequiresAuth
	case msg.TargetUserID != nil && *msg.TargetUserID != "" && *msg.TargetUserID == client.UserID:
		// 2. User Match (Logged in user)
		return true
	default:
		// 3. Session Match (Anonymous user)
		return msg.TargetSessionID != nil && *msg.TargetSessionID == client.SessionID
	}
}

// resyncStreams has every stream refresh what it shows, once a message was lost
// before it reached the loop.
func (b *Broker) resyncStreams() {
	b.recent.forget()
	for _, client := range b.Clients {
		client.deliver(ResyncEvent, resyncMessage)
	}
}

// catchUp gives a page's first stream the refresh signals sent since the page
// was requested, or has the page refresh all it shows when they are no longer
// all known.
func (b *Broker) catchUp(client clientConnection) {
	if client.since.IsZero() {
		return
	}
	since := client.since
	if b.relay != nil && b.relay.Load() != nil {
		since = since.Add(-relayClockSkew)
	}
	missed, complete := b.recent.since(since)
	if !complete {
		client.deliver(ResyncEvent, resyncMessage)
		return
	}
	for _, msg := range missed {
		if b.reaches(msg, client) {
			client.deliver(msg.Key, msg.Content)
		}
	}
}

func (c clientConnection) deliver(key, content string) {
	if c.queue != nil {
		c.queue.push(key, content)
		return
	}
	select {
	case c.Channel <- content:
	default:
	}
}

// ServeHTTP handles the long-running SSE connection
func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Identify the current user. Authorization to receive broadcasts is
	// decided by the panel's middleware and carried in via WithAuthorized.
	ctx := ctxbase.NewContext(r, w)
	var userID string
	if user, ok := ctx.User(); ok {
		userID = user.GetID()
	}
	sessionID := ctx.AnonSession()

	flusher, ok := w.(http.Flusher)
	if !ok {
		i18n.Error(r.Context(), w, "errors.streaming_unsupported", http.StatusInternalServerError)
		return
	}
	select {
	case <-b.closing():
		i18n.Error(r.Context(), w, "errors.sse_unavailable", http.StatusServiceUnavailable)
		return
	default:
	}
	limits := config.From(r.Context()).GetStreams()
	client := streamClient(userID, sessionID)
	if !b.streams.acquire(client, limits.Max, limits.PerClient) {
		logger.Warn("[SSE] Refused a stream: the open stream limit (Streams.Max or Streams.PerClient) is reached")
		w.Header().Set("Retry-After", "30")
		i18n.Error(r.Context(), w, "errors.sse_unavailable", http.StatusServiceUnavailable)
		return
	}
	defer b.streams.release(client)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Stops nginx issue

	fmt.Fprintf(w, ": connection established\n\n")
	flusher.Flush()
	logger.Debug("[SSE] Connection response flushed.")

	// Register client. Use a bounded wait so a stalled broker loop can't
	// hang this HTTP goroutine indefinitely.
	messageChan := make(chan string, ClientMessageBufferSize)
	queue := newClientQueue()
	select {
	case b.NewClients <- clientConnection{
		Channel:    messageChan,
		UserID:     userID,
		SessionID:  sessionID,
		Authorized: isAuthorized(r),
		PanelPath:  ctx.PanelPath(),
		queue:      queue,
		since:      sinceTime(r.URL.Query().Get(SinceParam)),
	}:
	case <-time.After(time.Second):
		logger.Warn("[SSE] Timed out registering client; broker stalled")
		i18n.Error(r.Context(), w, "errors.sse_unavailable", http.StatusServiceUnavailable)
		return
	case <-r.Context().Done():
		return
	case <-b.closing():
		return
	}

	defer func() {
		// Non-blocking cleanup: if the broker loop has stopped accepting
		// (e.g. the server is shutting down), avoid deadlocking the
		// HTTP goroutine on an unbuffered channel send. A closed broker's
		// loop has ended, and has no streams to forget.
		select {
		case b.ClosingClients <- messageChan:
		case <-b.closing():
		case <-time.After(time.Second):
			logger.Warn("[SSE] Timed out delivering client close signal")
		}
	}()

	heartbeat := time.NewTicker(heartbeatInterval)
	defer heartbeat.Stop()

	var recheckTick <-chan time.Time
	recheck := recheckFor(r)
	if recheck != nil {
		ticker := time.NewTicker(limits.Recheck)
		defer ticker.Stop()
		recheckTick = ticker.C
	}

	var lifetimeEnd <-chan time.Time
	if userID == "" && limits.AnonymousLifetime > 0 {
		timer := time.NewTimer(limits.AnonymousLifetime)
		defer timer.Stop()
		lifetimeEnd = timer.C
	}

	notify := r.Context().Done()

	for {
		select {
		case <-notify:
			return
		case <-b.closing():
			return
		case <-lifetimeEnd:
			// An open page opens a new stream; one nobody reads ends here.
			fmt.Fprintf(w, "data: %s\n\n", reconnectMessage)
			flusher.Flush()
			return
		case <-recheckTick:
			if !recheck() {
				fmt.Fprintf(w, "data: %s\n\n", reconnectMessage)
				flusher.Flush()
				return
			}
		case <-heartbeat.C:
			fmt.Fprintf(w, "data: %s\n\n", heartbeatMessage)
			flusher.Flush()
		case <-queue.ready:
			messages := queue.take()
			for _, msg := range messages {
				fmt.Fprintf(w, "data: %s\n\n", msg)
			}
			flusher.Flush()
			if slices.Contains(messages, reconnectMessage) {
				return
			}
		}
	}
}

// SendToSession targets a specific anonymous session
func (b *Broker) SendToSession(sessionID string, eventName string, payload any) {
	if sessionID == "" {
		return
	}
	b.send("", &sessionID, eventName, payload)
}

// SendToUser targets a specific user ID
func (b *Broker) SendToUser(userID string, eventName string, payload any) {
	if userID == "" {
		return
	}
	b.send(userID, nil, eventName, payload)
}

// Broadcast sends to everyone: every authorized stream of every panel of the
// app, since its panels share the broker. Send an event about one panel's
// data through ForPanel.
func (b *Broker) Broadcast(eventName string, payload any) {
	b.send("", nil, eventName, payload)
}

func (b *Broker) UpdateByFEID(feID string) {
	b.Broadcast("sync-"+feID, nil)
}

// feSyncPrefixEvent is the reserved event type used to trigger a prefix-matched
// refresh. The client (sse.js) handles it specially: it finds every element
// whose id starts with Payload.prefix and fires that element's normal
// "sync-<feid>" trigger, so existing per-component htmx wiring keeps working.
const feSyncPrefixEvent = "fe-sync-prefix"
const feEventPrefixEvent = "fe-event-prefix"
const recordChangedEventPrefix = "record-changed-"
const recordDeletedEventPrefix = "record-deleted-"
const recordInvalidEventPrefix = "record-invalid-"

// RecordEventPayload identifies the record affected by an advisory form event.
type RecordEventPayload struct {
	RecordID       string `json:"recordId,omitempty"`
	ChangedAt      int64  `json:"changedAt"`
	OriginInstance string `json:"originInstance,omitempty"`
	AllRecords     bool   `json:"allRecords,omitempty"`
	// Url is an optional destination editors are redirected to after an
	// advisory (e.g. record-invalid) is dismissed.
	Url string `json:"url,omitempty"`
	// Title and Message carry optional human-readable details explaining why
	// the advisory was raised. The client falls back to translated defaults.
	Title   string `json:"title,omitempty"`
	Message string `json:"message,omitempty"`
}

// UpdateByFEIDPrefix refreshes every front-end component whose FEID starts with
// the given prefix, in a single broadcast — no need to enumerate each full
// FEID. Assign structured IDs with .ID("event-list"), .ID("event-table"),
// etc., then call UpdateByFEIDPrefix("event-") to refresh them all at once.
func (b *Broker) UpdateByFEIDPrefix(prefix string) {
	if prefix == "" {
		return
	}
	b.Broadcast(feSyncPrefixEvent, map[string]string{"prefix": prefix})
}

// SendToUserByFEIDPrefix is the user-scoped variant of UpdateByFEIDPrefix.
func (b *Broker) SendToUserByFEIDPrefix(userID string, prefix string) {
	if prefix == "" {
		return
	}
	b.SendToUser(userID, feSyncPrefixEvent, map[string]string{"prefix": prefix})
}

// SendToSessionByFEIDPrefix is the anonymous-session-scoped variant.
func (b *Broker) SendToSessionByFEIDPrefix(sessionID string, prefix string) {
	if prefix == "" {
		return
	}
	b.SendToSession(sessionID, feSyncPrefixEvent, map[string]string{"prefix": prefix})
}

func feEventPrefixPayload(prefix string, eventName string, payload any) map[string]any {
	return map[string]any{
		"prefix":    prefix,
		"eventName": eventName,
		"detail":    payload,
	}
}

// BroadcastEventByFEIDPrefix sends a component-scoped event to every matching FEID.
func (b *Broker) BroadcastEventByFEIDPrefix(prefix string, eventName string, payload any) {
	if prefix == "" || eventName == "" {
		return
	}
	b.Broadcast(feEventPrefixEvent, feEventPrefixPayload(prefix, eventName, payload))
}

// SendEventToUserByFEIDPrefix is the user-scoped variant.
func (b *Broker) SendEventToUserByFEIDPrefix(userID string, prefix string, eventName string, payload any) {
	if prefix == "" || eventName == "" {
		return
	}
	b.SendToUser(userID, feEventPrefixEvent, feEventPrefixPayload(prefix, eventName, payload))
}

// SendEventToSessionByFEIDPrefix is the anonymous-session-scoped variant.
func (b *Broker) SendEventToSessionByFEIDPrefix(sessionID string, prefix string, eventName string, payload any) {
	if prefix == "" || eventName == "" {
		return
	}
	b.SendToSession(sessionID, feEventPrefixEvent, feEventPrefixPayload(prefix, eventName, payload))
}

// RecordAdvisory carries optional human-readable details explaining why a
// record advisory was raised. Every field is optional; the client falls back
// to its translated defaults when a field is left empty.
type RecordAdvisory struct {
	// Title replaces the default dialog title.
	Title string
	// Message replaces the default dialog body text.
	Message string
	// Url is an optional destination editors are redirected to after an
	// advisory (record-deleted, record-invalid) is dismissed, such as the
	// records' list. Without one, a deleted record's page goes to the panel's
	// root, and a modal form only closes.
	Url string
}

func firstAdvisory(opts []RecordAdvisory) RecordAdvisory {
	if len(opts) > 0 {
		return opts[0]
	}
	return RecordAdvisory{}
}

// FormAdvisorySource identifies the record being edited and the form copy that
// originated a record advisory. Form request contexts (e.g. ctxform.FormSubmit)
// implement it so form-originated advisories can exempt the submitting client
// without the sse package depending on the form framework.
type FormAdvisorySource interface {
	// GetRecordID returns the id of the record the form is editing.
	GetRecordID() string
	// RecordInstanceID returns the identifier of the originating form copy,
	// or an empty string when the request did not originate from a form.
	RecordInstanceID() string
}

// RecordChanged warns every open form with the matching FEID and record ID.
// It is intended for background processes and other writes outside a form.
func (b *Broker) RecordChanged(feID string, recordID string, opts ...RecordAdvisory) {
	b.recordChanged(feID, recordID, "", opts...)
}

// RecordChangedFromForm is the form-originated variant. Matching clients use
// originInstance to avoid warning the form that performed the update.
func (b *Broker) RecordChangedFromForm(feID string, recordID string, originInstance string, opts ...RecordAdvisory) {
	b.recordChanged(feID, recordID, iridiumid.SanitizeFEID(originInstance), opts...)
}

// RecordInvalid warns every open form with the matching FEID that the record
// it is editing is no longer valid. Editors are forced to dismiss the form;
// the advisory Url is an optional destination to redirect them to afterwards.
func (b *Broker) RecordInvalid(feID string, recordID string, opts ...RecordAdvisory) {
	b.recordInvalidEvent(feID, recordID, "", false, opts...)
}

// RecordInvalidFromForm is the form-originated variant of RecordInvalid. The
// record id and originating form instance id are read from ctx (a
// FormAdvisorySource such as ctxform.FormSubmit), so callers only supply the
// FEID and any optional advisory details:
//
//	sse.From(ctx.GetRequest().Context()).RecordInvalidFromForm(ctx, "event-form",
//		sse.RecordAdvisory{Title: "This event has changed", Message: "..."})
//
// Matching clients use the origin instance to avoid warning the form whose own
// save triggered the invalidation (e.g. a save that moves the record into a
// state where it can no longer be edited).
func (b *Broker) RecordInvalidFromForm(ctx FormAdvisorySource, feID string, opts ...RecordAdvisory) {
	if ctx == nil || feID == "" {
		return
	}
	b.recordInvalidEvent(feID, ctx.GetRecordID(), iridiumid.SanitizeFEID(ctx.RecordInstanceID()), false, opts...)
}

// RecordChangedByFEIDPrefix warns matching prefixed forms editing this record.
func (b *Broker) RecordChangedByFEIDPrefix(prefix string, recordID string, opts ...RecordAdvisory) {
	b.recordEventByFEIDPrefix("record-changed", prefix, recordID, "", false, opts...)
}

// RecordInvalidByFEIDPrefix warns matching prefixed forms that the record is invalid.
func (b *Broker) RecordInvalidByFEIDPrefix(prefix string, recordID string, opts ...RecordAdvisory) {
	b.recordEventByFEIDPrefix("record-invalid", prefix, recordID, "", false, opts...)
}

// RecordInvalidFromFormByFEIDPrefix is the prefixed form-originated variant.
func (b *Broker) RecordInvalidFromFormByFEIDPrefix(ctx FormAdvisorySource, prefix string, opts ...RecordAdvisory) {
	if ctx == nil || prefix == "" {
		return
	}
	b.recordEventByFEIDPrefix(
		"record-invalid",
		prefix,
		ctx.GetRecordID(),
		iridiumid.SanitizeFEID(ctx.RecordInstanceID()),
		false,
		opts...,
	)
}

// RecordChangedFromFormByFEIDPrefix is the form-originated prefix variant.
func (b *Broker) RecordChangedFromFormByFEIDPrefix(prefix string, recordID string, originInstance string, opts ...RecordAdvisory) {
	b.recordEventByFEIDPrefix(
		"record-changed",
		prefix,
		recordID,
		iridiumid.SanitizeFEID(originInstance),
		false,
		opts...,
	)
}

// MassRecordsChanged warns every open form addressed by this FEID regardless
// of which record it is editing.
func (b *Broker) MassRecordsChanged(feID string, opts ...RecordAdvisory) {
	b.recordEvent(recordChangedEventPrefix, feID, "", "", true, opts...)
}

// MassRecordsChangedByFEIDPrefix is the prefixed form variant.
func (b *Broker) MassRecordsChangedByFEIDPrefix(prefix string, opts ...RecordAdvisory) {
	b.recordEventByFEIDPrefix("record-changed", prefix, "", "", true, opts...)
}

// MassRecordsInvalid warns every open form addressed by this FEID that its
// backing data is invalid, regardless of which record it is editing.
func (b *Broker) MassRecordsInvalid(feID string, opts ...RecordAdvisory) {
	b.recordInvalidEvent(feID, "", "", true, opts...)
}

// MassRecordsInvalidByFEIDPrefix is the prefixed form variant.
func (b *Broker) MassRecordsInvalidByFEIDPrefix(prefix string, opts ...RecordAdvisory) {
	b.recordEventByFEIDPrefix("record-invalid", prefix, "", "", true, opts...)
}

func (b *Broker) recordChanged(feID string, recordID string, originInstance string, opts ...RecordAdvisory) {
	b.recordEvent(recordChangedEventPrefix, feID, recordID, originInstance, false, opts...)
}

func (b *Broker) recordInvalidEvent(feID string, recordID string, originInstance string, allRecords bool, opts ...RecordAdvisory) {
	b.recordEvent(recordInvalidEventPrefix, feID, recordID, originInstance, allRecords, opts...)
}

// RecordDeleted warns every open form with the matching FEID and record ID
// that its backing record no longer exists.
func (b *Broker) RecordDeleted(feID string, recordID string, opts ...RecordAdvisory) {
	b.recordEvent(recordDeletedEventPrefix, feID, recordID, "", false, opts...)
}

// RecordDeletedByFEIDPrefix warns matching prefixed forms editing this record.
func (b *Broker) RecordDeletedByFEIDPrefix(prefix string, recordID string, opts ...RecordAdvisory) {
	b.recordEventByFEIDPrefix("record-deleted", prefix, recordID, "", false, opts...)
}

// MassRecordsDeleted warns every open form addressed by this FEID regardless
// of which record it is editing.
func (b *Broker) MassRecordsDeleted(feID string, opts ...RecordAdvisory) {
	b.recordEvent(recordDeletedEventPrefix, feID, "", "", true, opts...)
}

// MassRecordsDeletedByFEIDPrefix is the prefixed form variant.
func (b *Broker) MassRecordsDeletedByFEIDPrefix(prefix string, opts ...RecordAdvisory) {
	b.recordEventByFEIDPrefix("record-deleted", prefix, "", "", true, opts...)
}

func (b *Broker) recordEvent(
	eventPrefix string,
	feID string,
	recordID string,
	originInstance string,
	allRecords bool,
	opts ...RecordAdvisory,
) {
	feID = iridiumid.SanitizeFEID(feID)
	if b == nil || feID == "" || (recordID == "" && !allRecords) {
		return
	}
	advisory := firstAdvisory(opts)
	b.Broadcast(eventPrefix+feID, RecordEventPayload{
		RecordID:       recordID,
		ChangedAt:      time.Now().UnixMicro(),
		OriginInstance: originInstance,
		AllRecords:     allRecords,
		Url:            advisory.Url,
		Title:          advisory.Title,
		Message:        advisory.Message,
	})
}

func (b *Broker) recordEventByFEIDPrefix(
	eventName string,
	prefix string,
	recordID string,
	originInstance string,
	allRecords bool,
	opts ...RecordAdvisory,
) {
	if b == nil || prefix == "" || (recordID == "" && !allRecords) {
		return
	}
	advisory := firstAdvisory(opts)
	b.BroadcastEventByFEIDPrefix(prefix, eventName, RecordEventPayload{
		RecordID:       recordID,
		ChangedAt:      time.Now().UnixMicro(),
		OriginInstance: originInstance,
		AllRecords:     allRecords,
		Url:            advisory.Url,
		Title:          advisory.Title,
		Message:        advisory.Message,
	})
}

// send accepts a target id, event name, and a payload. Payload is automatically marshalled into json before being sent.
// Safe to call on a nil receiver (From of a context without a broker).
func (b *Broker) send(targetUserID string, targetSessionID *string, eventName string, payload any) {
	if b == nil {
		return
	}
	msg := StreamMessage{
		Type:    eventName,
		Payload: payload,
	}

	jsonBytes, err := json.Marshal(msg)
	if err != nil {
		logger.Error("[SSE] Error marshaling message: %v", err)
		return
	}

	internalMsg := internalMessage{
		Content:     string(jsonBytes),
		Key:         messageKey(eventName, payload),
		TargetPanel: b.panel,
	}

	// Determine routing
	if targetUserID != "" {
		internalMsg.TargetUserID = &targetUserID
	}
	if targetSessionID != nil {
		internalMsg.TargetSessionID = targetSessionID
	}

	b.enqueue(internalMsg, eventName)
	b.relayed(internalMsg)
}

// enqueue hands msg to the broker loop. It never blocks the caller on a full
// Notifier buffer: if the broker is stalled or saturated, it drops the
// message and logs rather than propagate backpressure into the request
// handlers that sent it; the streams then resync.
func (b *Broker) enqueue(msg internalMessage, name string) {
	select {
	case b.Notifier <- msg:
	default:
		logger.Warn("[SSE] Notifier buffer full; dropping event " + name + " (streams will resync)")
		if b.dropped != nil {
			b.dropped.Store(true)
		}
	}
}
