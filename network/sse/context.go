package sse

import "context"

type brokerKey struct{}

// NewContext returns ctx carrying b, the broker of the app ctx belongs to.
// An app's requests carry its broker; code outside them (a job, a goroutine)
// takes it from the app's Context.
func NewContext(ctx context.Context, b *Broker) context.Context {
	return context.WithValue(ctx, brokerKey{}, b)
}

// From returns the broker ctx carries: its app's. A context without one
// returns nil, on which the send methods (SendToUser, Broadcast, ForPanel's
// and the rest) do nothing.
func From(ctx context.Context) *Broker {
	if ctx == nil {
		return nil
	}
	b, _ := ctx.Value(brokerKey{}).(*Broker)
	return b
}
