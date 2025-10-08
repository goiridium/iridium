package driver

import (
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
)

type IDriver[T any] interface {
	// Query operations
	ListQuery(columns collections.OrderedMap[string, column.IColumnConcrete[T]], filters collections.OrderedMap[string, filter.IFilters], ctx *context.ColumnContext) (*ListQueryResult[T], error)
	FindByID(id string) (*T, error)
	FindByIDRaw(id string) (map[string][]string, error)

	// CRUD operations
	Create(data map[string]interface{}) (*T, error)
	Update(id string, data map[string]interface{}) (*T, error)
	Delete(id string) error
	BulkDelete(ids []string) error

	// Validation and schema
	GetSchema() map[string]FieldDefinition
	ValidateData(data map[string]interface{}) error

	// Driver metadata
	GetName() string
	GetType() DriverType

	// Query capabilities
	SupportsFiltering() bool
	SupportsSearching() bool
	SupportsSorting() bool
}

// Query builder interface for drivers that support custom queries
type IQueryableDriver[T any] interface {
	IDriver[T]
	ApplyFilter(filterName string, value string, ctx *context.ColumnContext) error
	ApplySearch(searchTerm string, ctx *context.ColumnContext) error
	ApplySort(column string, direction string, ctx *context.ColumnContext) error
}

type DriverType string

const (
	DatabaseDriver DriverType = "database"
	ArrayDriver    DriverType = "array"
	APIDriver      DriverType = "api"
	CustomDriver   DriverType = "custom"
)

type FieldDefinition struct {
	Name         string
	Type         string
	Required     bool
	Searchable   bool
	Sortable     bool
	Filterable   bool
	DefaultValue interface{}
}

type ListQueryResult[T any] struct {
	Columns []string
	Rows    []ListQueryResultRow[T]
	Count   int64
	Page    int64
	Limit   int
}

type ListQueryResultRow[T any] struct {
	ID              string
	Data            []string
	ColumnInstances []column.IColumnInstance[T]
}
