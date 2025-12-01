package driver

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type IDriver[T core.Model] interface {
	IDriverTemplate
	// Query operations
	ListQuery(columns []IDriverColumn[T], filters []IDriverFilter[T], ctx *context.ColumnContext) (*ListQueryResult[T], error)
	FindByID(id string) (*T, error)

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

type IDriverTemplate interface {
	GetName() string
	GetDriverImportPath() string
	GetDriverSearchQueryName() string
	GetDriverSortQueryName() string
	GetDriverFilterQueryName() string
}

// Query builder interface for drivers that support custom queries
type IQueryableDriver[T core.Model] interface {
	IDriver[T]
	ApplyFilter(filterName string, value string, ctx *context.ColumnContext) error
	ApplySearch(searchTerm string, ctx *context.ColumnContext) error
	ApplySort(column string, direction string, ctx *context.ColumnContext) error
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
