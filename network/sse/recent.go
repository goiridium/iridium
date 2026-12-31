package sse

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
)

// RecentSignalLimit bounds the refresh signals a broker remembers for the
// pages still on their way to the browser (see SinceParam).
const RecentSignalLimit = 256

// SinceParam is the query parameter of a page's first stream: when the page
// was requested (PageRequested). What the page shows was read after that, but a
// change since then found no stream to tell, so the stream starts with the
// refresh signals sent in between. A page's later streams ask for none: the
// page refreshes all it shows instead.
const SinceParam = "since"

// relayClockSkew is how far apart the clocks of the processes that serve an app
// may be: the one that rendered a page may not be the one its stream is on.
const relayClockSkew = 2 * time.Second

type requestedKey struct{}

// WithRequested returns ctx knowing when its request arrived, before anything
// was read for the page it may render.
func WithRequested(ctx context.Context, at time.Time) context.Context {
	return context.WithValue(ctx, requestedKey{}, at)
}

// PageRequested is when ctx's request arrived, as the page gives it to its
// first stream (data-sse-since), or "" when ctx doesn't know.
func PageRequested(ctx context.Context) string {
	at, ok := ctx.Value(requestedKey{}).(time.Time)
	if !ok {
		return ""
	}
	return strconv.FormatInt(at.UnixMilli(), 10)
}

// sinceTime reads SinceParam's value, and returns the zero time for any other.
func sinceTime(value string) time.Time {
	ms, err := strconv.ParseInt(value, 10, 64)
	if err != nil || ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// recentSignals remembers the refresh signals the broker's loop has handled,
// the newest for each component or record. Only the loop uses it.
type recentSignals struct {
	// gap is when a signal was last left out of the list, or when the list
	// began: a page requested by then may have missed one it doesn't have.
	gap     time.Time
	signals []recentSignal // oldest first
}

type recentSignal struct {
	at  time.Time
	msg internalMessage
}

func (r *recentSignals) note(msg internalMessage) {
	if r == nil || strings.HasPrefix(msg.Key, "\x00") || msg.Key == ReconnectEvent {
		return
	}
	r.signals = slices.DeleteFunc(r.signals, func(s recentSignal) bool { return s.msg.sameSignal(msg) })
	if len(r.signals) >= RecentSignalLimit {
		r.gap = r.signals[0].at
		r.signals = slices.Delete(r.signals, 0, 1)
	}
	r.signals = append(r.signals, recentSignal{at: time.Now(), msg: msg})
}

// forget empties the list once a message is known to be lost.
func (r *recentSignals) forget() {
	if r == nil {
		return
	}
	r.gap = time.Now()
	clear(r.signals)
	r.signals = r.signals[:0]
}

// since returns the signals handled from at on, oldest first, and whether the
// list goes back that far.
func (r *recentSignals) since(at time.Time) (missed []internalMessage, complete bool) {
	if r == nil || !at.After(r.gap) {
		return nil, false
	}
	for _, signal := range r.signals {
		if !signal.at.Before(at) {
			missed = append(missed, signal.msg)
		}
	}
	return missed, true
}

// sameSignal reports whether msg and other tell the same streams the same.
func (msg internalMessage) sameSignal(other internalMessage) bool {
	return msg.Key == other.Key && msg.TargetPanel == other.TargetPanel &&
		sameTarget(msg.TargetUserID, other.TargetUserID) && sameTarget(msg.TargetSessionID, other.TargetSessionID)
}

func sameTarget(a, b *string) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}
