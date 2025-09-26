package driver

import (
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
)

type IDriver[T any] interface {
	// QueryFn operations
	ListQuery(columns collections.OrderedMap[string, column.IColumn], filters collections.OrderedMap[string, filter.IFilters], ctx *context.ColumnContext) (*ListQueryResult, error)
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

	// IDriver metadata
	GetName() string
	GetType() DriverType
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

type ListQueryResult struct {
	Columns []string
	Rows    []ListQueryResultRow
	Count   int64
	Page    int64
	Limit   int
}

type ListQueryResultRow struct {
	ID   string
	Data []string
}
