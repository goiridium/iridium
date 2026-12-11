// Package fallback holds the config Iridium's own tests give code that runs
// outside every app (a component rendered on its own, a handler called
// without the app's routes). Apps can't import it: their code reaches its
// app's config through the request's context, or the app's Context.
package fallback

import "sync"

var (
	mu     sync.RWMutex
	config any
)

// SetConfig makes cfg (a *config.IridiumConfig, or nil for none) the config
// config.From returns for a context that carries no app.
func SetConfig(cfg any) {
	mu.Lock()
	defer mu.Unlock()
	config = cfg
}

// Config returns what SetConfig was given.
func Config() any {
	mu.RLock()
	defer mu.RUnlock()
	return config
}

// ConfigOr returns what SetConfig was given or, when it was given nothing,
// keeps what make returns and returns that.
func ConfigOr(make func() any) any {
	mu.Lock()
	defer mu.Unlock()
	if config == nil {
		config = make()
	}
	return config
}
