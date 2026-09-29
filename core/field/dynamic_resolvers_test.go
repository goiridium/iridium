package field

import (
	"sync/atomic"
	"testing"
	"time"
)

// Resolvers are registered the first time a type is constructed, which can be
// during a request (a schema built by a callback). The helper marked a type
// registered before registering it, so a second request using the type at the
// same time went on to resolve it before its resolvers existed and rendered an
// error. A second caller now waits for the registration to finish.
func TestASecondCallerWaitsForTheRegistrationToFinish(t *testing.T) {
	type concurrentlyRegistered struct{}
	started := make(chan struct{})
	var registered atomic.Bool
	go registerFieldResolverOnce[concurrentlyRegistered](func() {
		close(started)
		time.Sleep(50 * time.Millisecond)
		registered.Store(true)
	})
	<-started

	registerFieldResolverOnce[concurrentlyRegistered](func() {
		t.Error("the type was registered a second time")
	})
	if !registered.Load() {
		t.Fatal("the second caller returned before the registration had finished")
	}
}
