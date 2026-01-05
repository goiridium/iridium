package driver

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

type IDriver[T core.Model] interface {
	GetName() string
	// Query operations
	ListQuery(columns []IDriverColumn[T], filters []IDriverFilter[T], ctx *ctxDriver.ColumnContext) (*ListQueryResult[T], error)
	FindByID(id string, relations ...string) (*T, error)

	// CRUD operations
	Create(v *T) (*T, error)
	Update(new *T) (*T, error)
	Upsert(new *T) (*T, error)
	Delete(v *T) error
	BulkDelete(vs []T) error

	// Query capabilities
	SupportsFiltering() bool
	SupportsSearching() bool
	SupportsSorting() bool
}

// Query builder interface for drivers that support custom queries
type IQueryableDriver[T core.Model] interface {
	IDriver[T]
	ApplyFilter(filterName string, value string, ctx *ctxDriver.ColumnContext) error
	ApplySearch(searchTerm string, ctx *ctxDriver.ColumnContext) error
	ApplySort(column string, direction string, ctx *ctxDriver.ColumnContext) error
}

type ListQueryResult[T core.Model] struct {
	Columns []string
	Rows    []ListQueryResultRow[T]
	Count   int64
	Page    int64
	Limit   int
}

type ListQueryResultRow[T core.Model] struct {
	ID    string
	Data  []string
	Model T
}
