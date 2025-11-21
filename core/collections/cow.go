package collections

import (
	"sync"
	"sync/atomic"
)

// CowMap is a copy-on-write thread safe map implementation.
// It provides O(1) looks ups. This is used in our registry as it is very read heavy and incredible write light
// Writing should only happen at boot up ideally.
type CowMap[K comparable, V any] struct {
	mu    sync.Mutex
	value atomic.Value // holds map[K]V
}

// NewCowMap creates a new empty cow (copy-on-write) map.
func NewCowMap[K comparable, V any]() *CowMap[K, V] {
	c := &CowMap[K, V]{}
	c.value.Store(make(map[K]V))
	return c
}

func (c *CowMap[K, V]) Load() map[K]V {
	return c.value.Load().(map[K]V)
}

func (c *CowMap[K, V]) LoadByKey(k K) (value V, found bool) {
	value, found = c.Load()[k]
	return
}

func (c *CowMap[K, V]) Store(key K, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	oldMap := c.Load()
	newMap := make(map[K]V, len(oldMap)+1)
	for k, v := range oldMap {
		newMap[k] = v
	}
	newMap[key] = val
	c.value.Store(newMap)
}
