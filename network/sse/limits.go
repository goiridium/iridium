package sse

import (
	"strconv"
	"sync"
	"time"
)

// MaxStreams caps the streams open at once, across every panel. Past it a new
// stream is refused with 503 until one closes, so open streams can't take the
// server's memory and goroutines without bound. 0 is no limit. Set it at boot.
var MaxStreams = 10000

// MaxStreamsPerClient caps the streams one browser has open at once: those of
// its signed-in user, or else of its anonymous ID. Past it a new stream is
// refused with 503. 0 is no limit. Set it at boot.
var MaxStreamsPerClient = 32

// AnonymousStreamLifetime ends a stream without a signed-in user after this
// long, with ReconnectEvent, so its page opens a new one: a stream nobody
// reads doesn't hold its place for as long as the client keeps it open. 0
// keeps anonymous streams open. Set it at boot.
var AnonymousStreamLifetime = 30 * time.Minute

// streamCounter counts the open streams, in all and by client.
type streamCounter struct {
	mu       sync.Mutex
	total    int
	byClient map[string]int
}

func newStreamCounter() *streamCounter {
	return &streamCounter{byClient: map[string]int{}}
}

// streamClient is what a stream counts against for MaxStreamsPerClient: its
// signed-in user, else its anonymous ID, else nothing.
func streamClient(userID uint, sessionID string) string {
	switch {
	case userID != 0:
		return "user:" + strconv.FormatUint(uint64(userID), 10)
	case sessionID != "":
		return "anonymous:" + sessionID
	}
	return ""
}

// acquire takes a place for a new stream of client, or reports false when a
// limit is reached. A nil counter (a broker not made by NewBroker) has none.
func (c *streamCounter) acquire(client string) bool {
	if c == nil {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if MaxStreams > 0 && c.total >= MaxStreams {
		return false
	}
	if client != "" && MaxStreamsPerClient > 0 && c.byClient[client] >= MaxStreamsPerClient {
		return false
	}
	c.total++
	if client != "" {
		c.byClient[client]++
	}
	return true
}

// release gives back the place acquire took for a stream of client.
func (c *streamCounter) release(client string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total--
	if client == "" {
		return
	}
	if c.byClient[client] <= 1 {
		delete(c.byClient, client)
		return
	}
	c.byClient[client]--
}
