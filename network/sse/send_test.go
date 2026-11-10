package sse

import (
	"reflect"
	"testing"
)

// Broker.Send was documented as sending to the current user, but it
// broadcast to every authorized stream of every panel: an app that trusted
// the comment showed one user's data to all of them. The broker's methods
// name who they reach (Broadcast, SendToUser, SendToSession, ForPanel).
func TestBrokerHasNoSendThatBroadcasts(t *testing.T) {
	if _, ok := reflect.TypeFor[*Broker]().MethodByName("Send"); ok {
		t.Fatal("Broker.Send is back: name who an event reaches (Broadcast, SendToUser, SendToSession)")
	}
}
