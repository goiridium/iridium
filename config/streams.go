package config

import "time"

// Streams limits the SSE streams an app keeps open: its pages' live
// connections, which carry notifications and refreshes. A setting left at
// zero takes its default, and a negative limit or lifetime turns it off.
type Streams struct {
	// Max caps the streams open at once, across the app's panels. Past it a
	// new stream is refused with 503 until one closes, so open streams can't
	// take the server's memory and goroutines without bound. Default 10000.
	Max int
	// PerClient caps the streams one browser has open at once: those of its
	// signed-in user, or else of its anonymous ID. Past it a new stream is
	// refused with 503. Default 32.
	PerClient int
	// AnonymousLifetime ends a stream without a signed-in user after this
	// long, asking its page to open a new one: a stream nobody reads doesn't
	// hold its place for as long as the client keeps it open. Default 30
	// minutes.
	AnonymousLifetime time.Duration
	// Recheck is how often a panel authorizes its open streams again: one
	// whose session has expired, whose user is gone or that the panel's
	// middleware now refuses asks its page to reconnect. It can't be turned
	// off. Default one minute.
	Recheck time.Duration
}

// GetStreams returns Streams with its defaults filled in; a limit or lifetime
// that is off is 0.
func (c *IridiumConfig) GetStreams() Streams {
	var s Streams
	if c != nil {
		s = c.Streams
	}
	s.Max = limitOrDefault(s.Max, 10000)
	s.PerClient = limitOrDefault(s.PerClient, 32)
	switch {
	case s.AnonymousLifetime < 0:
		s.AnonymousLifetime = 0
	case s.AnonymousLifetime == 0:
		s.AnonymousLifetime = 30 * time.Minute
	}
	if s.Recheck <= 0 {
		s.Recheck = time.Minute
	}
	return s
}
