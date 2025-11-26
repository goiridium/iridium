package driver

import (
	"fmt"
	"github.com/iridiumgo/iridium/core"
	"sync"
)

type Registry struct {
	drivers map[string]DriverFactory
	mu      sync.RWMutex
}

type DriverFactory func(config map[string]interface{}) (interface{}, error)

var globalRegistry = &Registry{
	drivers: make(map[string]DriverFactory),
}

func RegisterDriver(name string, factory DriverFactory) {
	globalRegistry.mu.Lock()
	defer globalRegistry.mu.Unlock()
	globalRegistry.drivers[name] = factory
}

func CreateDriver[T core.Model](name string, config map[string]interface{}) (IDriver[T], error) {
	globalRegistry.mu.RLock()
	factory, exists := globalRegistry.drivers[name]
	globalRegistry.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("driver %s not found", name)
	}

	driver, err := factory(config)
	if err != nil {
		return nil, err
	}

	typedDriver, ok := driver.(IDriver[T])
	if !ok {
		return nil, fmt.Errorf("driver %s does not implement ModelDriver[%T]", name, *new(T))
	}

	return typedDriver, nil
}

func GetAvailableDrivers() []string {
	globalRegistry.mu.RLock()
	defer globalRegistry.mu.RUnlock()

	drivers := make([]string, 0, len(globalRegistry.drivers))
	for name := range globalRegistry.drivers {
		drivers = append(drivers, name)
	}
	return drivers
}
