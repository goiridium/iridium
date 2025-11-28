package gormdriver

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
	components2 "github.com/iridiumgo/iridium/core/table/column/components"
	"gorm.io/gorm"
)

type GormDriver[T core.Model] struct {
	db   *gorm.DB
	name string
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

	column.RegisterColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterTextColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterIconColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterBadgeColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterImageColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterCustomColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()

	return newDriver
}

func NewGormDriver[T core.Model](db *gorm.DB) *GormDriver[T] {
	return &GormDriver[T]{db: db}
}
