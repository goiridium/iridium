package driver

import (
	"sync"
)

type Registry struct {
	drivers map[string]IDriverTemplate
	mu      sync.RWMutex
}

type DriverFactory func(config map[string]interface{}) (interface{}, error)

var GlobalRegistry = &Registry{
	drivers: make(map[string]IDriverTemplate),
}

func RegisterDriver(d IDriverTemplate) {
	GlobalRegistry.mu.Lock()
	defer GlobalRegistry.mu.Unlock()
	GlobalRegistry.drivers[d.GetName()] = d

}
