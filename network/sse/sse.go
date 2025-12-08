package sse

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

// StreamMessage defines the JSON structure expected by sse.js. It accepts any payload (that json serializable) + a event type.
// For example, notify will trigger a user's alpine.js notification handler to display a notification.
type StreamMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

// internalMessage wraps the content with a target for the dispatcher
type internalMessage struct {
	Content  string // The JSON string to send
	TargetID *uint  // 0 = broadcast, nil = current client (used when events are auth-less) , >0 = Specific User
}

type Broker struct {
	// Channels
	Notifier       chan internalMessage
	NewClients     chan clientConnection
	ClosingClients chan chan string

	// Clients maps clients to their user id
	Clients map[chan string]uint
	// RequiresAuth determines whether the broker should respect authorization
	RequiresAuth bool
}

type clientConnection struct {
	Channel chan string
	UserID  uint
}

var GlobalBroker *Broker

func NewBroker() *Broker {
	GlobalBroker = &Broker{
		Notifier:       make(chan internalMessage, 10), // Buffered to prevent blocking
		NewClients:     make(chan clientConnection),
		ClosingClients: make(chan chan string),
		Clients:        make(map[chan string]uint),
		RequiresAuth:   true,
	}

	return GlobalBroker
}

func (b *Broker) NoAuth() *Broker {
	b.RequiresAuth = false
	return b
}

// Start runs the broker loop in a goroutine. Needs to be called at startup
func (b *Broker) Start() *Broker {
	go b.listen()
	return b
}

func (b *Broker) listen() {
	for {
		select {
		case s := <-b.NewClients:
			b.Clients[s.Channel] = s.UserID
			logger.Debug("[SSE] New client connection")

		case s := <-b.ClosingClients:
			delete(b.Clients, s)
			logger.Debug("[SSE] Closing client connection")

		case msg := <-b.Notifier:
			for clientChan, userID := range b.Clients {
				shouldSend := false

				if msg.TargetID == nil {
					// nil means send to current client - but we can't determine "current" in broker
					// So skip nil messages in the broker (they shouldn't happen)
					continue
				} else if *msg.TargetID == 0 {
					// Broadcast to all
					shouldSend = true
				} else if *msg.TargetID == userID {
					// Specific user match
					shouldSend = true
				}

				if shouldSend {
					select {
					case clientChan <- msg.Content:
					default:
						// Skip if client buffer is full
					}
				}
			}
		}
	}
}

// ServeHTTP handles the long-running SSE connection
func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Authenticate the current users
	ctx := context.NewContext(r, w)
	userID := ctx.UserPtr().GetId()

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*") // TODO - update CORS
	w.Header().Set("X-Accel-Buffering", "no")          // Stops nginx issue

	fmt.Fprintf(w, ": connection established\n\n")
	flusher.Flush()
	logger.Debug("[SSE] Connection response flushed.")

	// Register client
	messageChan := make(chan string)
	b.NewClients <- clientConnection{
		Channel: messageChan,
		UserID:  userID,
	}

	defer func() {
		b.ClosingClients <- messageChan
	}()

	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	notify := r.Context().Done()

	for {
		select {
		case <-notify:
			return
		case <-heartbeat.C:
			// Send a keepalive message
			fmt.Fprintf(w, ": keepalive\n\n")
			flusher.Flush()
		case msg := <-messageChan:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		}
	}
}

// Broadcast sends an event to ALL connected clients. This works in an authenticated and non-authenticated broker
func (b *Broker) Broadcast(eventName string, payload any) {
	b.send(0, eventName, payload)
}

// SendToUser sends an event to the specified user ID. Your broker must be setup for authentication mode (default). Otherwise use Send
func (b *Broker) SendToUser(userID uint, eventName string, payload any) {
	if userID == 0 {
		return
	}
	b.send(userID, eventName, payload)
}

// Send sends an event to the current user.
func (b *Broker) Send(eventName string, payload any) {
	b.Broadcast(eventName, payload)
}

func (b *Broker) UpdateTable(feId string) {
	b.Broadcast("sync-"+feId, feId)
}

// send accepts a target id, event name, and a payload. Payload is automatically marshalled into json before being sent.
func (b *Broker) send(targetID uint, eventName string, payload any) {
	msg := StreamMessage{
		Type:    eventName,
		Payload: payload,
	}

	jsonBytes, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[SSE] Error marshaling message: %v", err)
		return
	}

	b.Notifier <- internalMessage{
		Content:  string(jsonBytes),
		TargetID: &targetID,
	}
}
