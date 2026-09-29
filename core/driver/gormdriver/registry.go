package gormdriver

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/core"
	"gorm.io/gorm"
)

type GormDriver[T core.Model] struct {
	db                *gorm.DB
	globalQueryFn     GormGlobalQuery
	afterSaveCallback func(model *T)
	queryMu           sync.RWMutex
	filterQueries     map[string]GormFilterQuery
	searchQueries     map[string]GormSearchQuery
	sortQueries       map[string]GormSortQuery
}

type DriverRegistry struct {
	db      *gorm.DB
	drivers map[reflect.Type]any
	mu      sync.RWMutex
}

// GlobalRegistry holds the database SetGlobalDB was given and the drivers Get
// built on it.
var GlobalRegistry = &DriverRegistry{drivers: make(map[reflect.Type]any)}

// SetGlobalDB sets the database Get builds its drivers on. Call it at startup,
// before Get. Setting another database starts the registry over: Get builds
// new drivers on it, and drivers it handed out before keep the old one.
func SetGlobalDB(db *gorm.DB) {
	GlobalRegistry.mu.Lock()
	defer GlobalRegistry.mu.Unlock()
	if GlobalRegistry.db == db {
		return
	}
	GlobalRegistry.db = db
	GlobalRegistry.drivers = make(map[reflect.Type]any)
}

// Get returns the registry's driver for T, built on the SetGlobalDB database
// the first time it is asked for. It is one driver shared by every caller:
// configuring it (WithGlobalQuery, WithFilter, WithAfterSave, ...) configures
// it for every user of Get[T]. Build a driver of your own with NewGormDriver
// for a configuration that must not be shared, such as a tenant scope.
func Get[T core.Model]() *GormDriver[T] {
	modelType := reflect.TypeFor[T]()

	GlobalRegistry.mu.RLock()
	db := GlobalRegistry.db
	existing, ok := GlobalRegistry.drivers[modelType]
	GlobalRegistry.mu.RUnlock()
	if db == nil {
		panic("gormdriver: no database for Get. Call SetGlobalDB() first.")
	}
	if ok {
		return existing.(*GormDriver[T])
	}

	GlobalRegistry.mu.Lock()
	defer GlobalRegistry.mu.Unlock()
	if existing, ok := GlobalRegistry.drivers[modelType]; ok {
		return existing.(*GormDriver[T])
	}
	newDriver := NewGormDriver[T](GlobalRegistry.db)
	GlobalRegistry.drivers[modelType] = newDriver
	return newDriver
}

// NewGormDriver returns a driver for T on db, apart from the registry Get uses.
func NewGormDriver[T core.Model](db *gorm.DB) *GormDriver[T] {
	return &GormDriver[T]{
		db:            db,
		filterQueries: make(map[string]GormFilterQuery),
		searchQueries: make(map[string]GormSearchQuery),
		sortQueries:   make(map[string]GormSortQuery),
	}
}
