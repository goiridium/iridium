package sse

import "sync"

// streamCounter counts a broker's open streams, in all and by client, against
// the app's limits (config.Streams).
type streamCounter struct {
	mu       sync.Mutex
	total    int
	byClient map[string]int
}

func newStreamCounter() *streamCounter {
	return &streamCounter{byClient: map[string]int{}}
}

// streamClient is what a stream counts against for Streams.PerClient: its
// signed-in user, else its anonymous ID, else nothing.
func streamClient(userID string, sessionID string) string {
	switch {
	case userID != "":
		return "user:" + userID
	case sessionID != "":
		return "anonymous:" + sessionID
	}
	return ""
}

// acquire takes a place for a new stream of client, or reports false when
// max streams in all, or perClient of client's, are open (0: no limit). A nil
// counter (a broker not made by NewBroker) has no limits.
func (c *streamCounter) acquire(client string, max, perClient int) bool {
	if c == nil {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if max > 0 && c.total >= max {
		return false
	}
	if client != "" && perClient > 0 && c.byClient[client] >= perClient {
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
