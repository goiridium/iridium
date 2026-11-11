package bootstrap

import (
	"sync"
	"time"

	"github.com/goiridium/iridium/core/logger"
)

// Registrations runs each key's registration once. Packages register their
// resolvers for a type the first time a value of it is constructed, which can
// happen during a request, so two requests can arrive at the same type
// together.
type Registrations struct {
	started sync.Map // key -> chan struct{}, closed when the registration ends
}

// registrationWait bounds how long a caller waits for another caller's
// registration of the same key. Registrations only store functions, so the
// bound is reached only if a registration comes back to its own key, where the
// caller would otherwise wait for itself.
var registrationWait = 5 * time.Second

// Do runs register the first time it is called for key. Any other caller for
// key returns once that registration has finished, so it never goes on to
// resolve a type whose resolvers aren't stored yet.
func (r *Registrations) Do(key any, register func()) {
	if done, ok := r.started.Load(key); ok {
		wait(key, done.(chan struct{}))
		return
	}
	done, loaded := r.started.LoadOrStore(key, make(chan struct{}))
	if loaded {
		wait(key, done.(chan struct{}))
		return
	}
	defer close(done.(chan struct{}))
	register()
}

func wait(key any, done chan struct{}) {
	select {
	case <-done:
		return
	default:
	}
	timer := time.NewTimer(registrationWait)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		logger.Warn("bootstrap: the registration of %v did not finish within %s (does it construct a value of its own type?); continuing", key, registrationWait)
	}
}
