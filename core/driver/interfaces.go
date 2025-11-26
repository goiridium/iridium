package driver

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type IDriver[T core.Model] interface {
	// Query operations
	ListQuery(columns []IDriverColumn[T], filters []IDriverFilter[T], ctx *context.ColumnContext) (*ListQueryResult[T], error)
	FindByID(id string) (*T, error)
	FindByIDRaw(id string) (map[string][]string, error)
	GetModelId(model *T) (string, error)

	// CRUD operations
	Create(v *T) (*T, error)
	Update(new *T) (*T, error)
	Upsert(new *T) (*T, error)
	Delete(v *T) error
	BulkDelete(vs []T) error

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
type IQueryableDriver[T core.Model] interface {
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
