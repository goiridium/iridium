package main

import (
	"net"
	"testing"
)

// The e2e server signs every request in and serves unauthenticated helpers,
// so it listens on loopback addresses only; it used to listen on every
// interface (":18787").
func TestLoopbackListenersListenOnLoopbackOnly(t *testing.T) {
	listeners, err := loopbackListeners("0")
	if err != nil {
		t.Fatal(err)
	}
	for _, listener := range listeners {
		t.Cleanup(func() { listener.Close() })
		addr, ok := listener.Addr().(*net.TCPAddr)
		if !ok || !addr.IP.IsLoopback() {
			t.Errorf("listening on %s, want a loopback address", listener.Addr())
		}
	}
	if len(listeners) == 0 {
		t.Fatal("no listeners")
	}
}
