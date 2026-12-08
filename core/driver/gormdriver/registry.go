package gormdriver

import (
	"sync"

	"github.com/goiridium/iridium/core"
	"gorm.io/gorm"
)

type GormDriver[T core.Model] struct {
	db                *gorm.DB
	globalQueryFn     GormGlobalQuery
	afterSaveCallback func(model *T)
	// saveAssociations lets a scoped Create, Update and Upsert save associations.
	saveAssociations bool
	queryMu          sync.RWMutex
	filterQueries    map[string]GormFilterQuery
	searchQueries    map[string]GormSearchQuery
	sortQueries      map[string]GormSortQuery
}

type DriverRegistry struct {
	db *gorm.DB
	mu sync.RWMutex
}

// GlobalRegistry holds the database SetGlobalDB was given, which New builds
// its drivers on.
var GlobalRegistry = &DriverRegistry{}

// SetGlobalDB sets the database New builds its drivers on. Call it at startup,
// before New. Drivers New handed out before keep the database they were built
// on.
func SetGlobalDB(db *gorm.DB) {
	GlobalRegistry.mu.Lock()
	defer GlobalRegistry.mu.Unlock()
	GlobalRegistry.db = db
}

// New returns a new driver for T on the SetGlobalDB database. Configuring it
// (WithGlobalQuery, WithFilter, WithAfterSave, ...) changes no other driver,
// so to share one configuration, keep the driver and pass it around.
func New[T core.Model]() *GormDriver[T] {
	GlobalRegistry.mu.RLock()
	db := GlobalRegistry.db
	GlobalRegistry.mu.RUnlock()
	if db == nil {
		panic("gormdriver: no database for New. Call SetGlobalDB() first.")
	}
	return NewWithDB[T](db)
}

// NewWithDB returns a new driver for T on db rather than the SetGlobalDB one.
func NewWithDB[T core.Model](db *gorm.DB) *GormDriver[T] {
	return &GormDriver[T]{
		db:            db,
		filterQueries: make(map[string]GormFilterQuery),
		searchQueries: make(map[string]GormSearchQuery),
		sortQueries:   make(map[string]GormSortQuery),
	}
}
