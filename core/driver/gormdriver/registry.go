package gormdriver

import (
	"sync"

	"github.com/iridiumgo/iridium/core"
	"gorm.io/gorm"
)

type GormDriver[T core.Model] struct {
	db                *gorm.DB
	globalQueryFn     GormGlobalQuery
	afterSaveCallback func(model *T)
	// saveAssociations lets a scoped Create and Upsert save associations.
	saveAssociations bool
	queryMu           sync.RWMutex
	filterQueries     map[string]GormFilterQuery
	searchQueries     map[string]GormSearchQuery
	sortQueries       map[string]GormSortQuery
}

type DriverRegistry struct {
	db *gorm.DB
	mu sync.RWMutex
}

// GlobalRegistry holds the database SetGlobalDB was given, which Get builds
// its drivers on.
var GlobalRegistry = &DriverRegistry{}

// SetGlobalDB sets the database Get builds its drivers on. Call it at startup,
// before Get. Drivers Get handed out before keep the database they were built
// on.
func SetGlobalDB(db *gorm.DB) {
	GlobalRegistry.mu.Lock()
	defer GlobalRegistry.mu.Unlock()
	GlobalRegistry.db = db
}

// Get returns a new driver for T on the SetGlobalDB database. Each call builds
// its own driver, so configuring one (WithGlobalQuery, WithFilter,
// WithAfterSave, ...) never changes another caller's. To share one
// configuration, keep the driver Get returned and pass it around.
func Get[T core.Model]() *GormDriver[T] {
	GlobalRegistry.mu.RLock()
	db := GlobalRegistry.db
	GlobalRegistry.mu.RUnlock()
	if db == nil {
		panic("gormdriver: no database for Get. Call SetGlobalDB() first.")
	}
	return NewGormDriver[T](db)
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
