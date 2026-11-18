package collections

import (
	"maps"
	"sync"
	"sync/atomic"
)

// CowMap is a copy-on-write thread safe map implementation.
// It provides O(1) looks ups. This is used in our registry as it is very read heavy and incredible write light
// Writing should only happen at boot up ideally.
//
// A write waits in pending, and the map readers see is copied once for the
// writes since the last read, not once per write: registrations come in runs,
// and copying the whole map for each one made filling it quadratic (2,000
// entries copied 134 MB).
type CowMap[K comparable, V any] struct {
	mu      sync.Mutex
	value   atomic.Value // holds map[K]V; never changed once stored
	pending map[K]V      // writes not yet in value; guarded by mu
	dirty   atomic.Bool  // pending is not empty
}

// NewCowMap creates a new empty cow (copy-on-write) map.
func NewCowMap[K comparable, V any]() *CowMap[K, V] {
	c := &CowMap[K, V]{}
	c.value.Store(make(map[K]V))
	return c
}

// Load returns the map with every write stored so far. The map must not be
// changed.
func (c *CowMap[K, V]) Load() map[K]V {
	if !c.dirty.Load() {
		return c.value.Load().(map[K]V)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	oldMap := c.value.Load().(map[K]V)
	if len(c.pending) == 0 {
		return oldMap
	}
	newMap := make(map[K]V, len(oldMap)+len(c.pending))
	maps.Copy(newMap, oldMap)
	maps.Copy(newMap, c.pending)
	c.value.Store(newMap)
	c.pending = nil
	c.dirty.Store(false)
	return newMap
}

// LoadByKey returns the value stored for k. It does not copy the map, so a
// caller that reads between writes should prefer it to Load.
func (c *CowMap[K, V]) LoadByKey(k K) (value V, found bool) {
	if !c.dirty.Load() {
		value, found = c.value.Load().(map[K]V)[k]
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if value, found = c.pending[k]; found {
		return
	}
	value, found = c.value.Load().(map[K]V)[k]
	return
}

func (c *CowMap[K, V]) Store(key K, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.pending == nil {
		c.pending = make(map[K]V)
	}
	c.pending[key] = val
	c.dirty.Store(true)
}
