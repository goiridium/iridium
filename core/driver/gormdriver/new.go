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

// New returns a new driver for T on db. Configuring it (WithGlobalQuery,
// WithFilter, WithAfterSave, ...) changes no other driver, so to share one
// configuration, keep the driver and pass it around. It panics on a nil db.
func New[T core.Model](db *gorm.DB) *GormDriver[T] {
	if db == nil {
		panic("gormdriver: New needs a database")
	}
	return &GormDriver[T]{
		db:            db,
		filterQueries: make(map[string]GormFilterQuery),
		searchQueries: make(map[string]GormSearchQuery),
		sortQueries:   make(map[string]GormSortQuery),
	}
}
