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

var (
	GlobalRegistry *DriverRegistry
	once           sync.Once
)

func SetGlobalDB(db *gorm.DB) {
	once.Do(func() {
		GlobalRegistry = &DriverRegistry{
			db:      db,
			drivers: make(map[reflect.Type]any),
		}
	})
}

func Get[T core.Model]() *GormDriver[T] {
	if GlobalRegistry == nil || GlobalRegistry.db == nil {
		panic("GlobalRegistry is not initialized. Call SetGlobalDB() first.")
	}

	modelType := reflect.TypeFor[T]()

	GlobalRegistry.mu.RLock()
	if driver, ok := GlobalRegistry.drivers[modelType]; ok {
		GlobalRegistry.mu.RUnlock()
		return driver.(*GormDriver[T])
	}
	GlobalRegistry.mu.RUnlock()

	GlobalRegistry.mu.Lock()
	defer GlobalRegistry.mu.Unlock()

	if driver, ok := GlobalRegistry.drivers[modelType]; ok {
		return driver.(*GormDriver[T])
	}

	newDriver := NewGormDriver[T](GlobalRegistry.db)
	GlobalRegistry.drivers[modelType] = newDriver

	return newDriver
}

func NewGormDriver[T core.Model](db *gorm.DB) *GormDriver[T] {
	SetGlobalDB(db)
	return &GormDriver[T]{
		db:            db,
		filterQueries: make(map[string]GormFilterQuery),
		searchQueries: make(map[string]GormSearchQuery),
		sortQueries:   make(map[string]GormSortQuery),
	}
}
