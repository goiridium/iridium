package table

import (
	"iridium/core/action"
	"iridium/core/collections"
	"iridium/core/enum"
)

type Table[T any] interface {
	GetColumns() *collections.OrderedMap[string, Column]
	GetColumnList() []Column
	GetColumnNames() []string
	GetBulkActions() []*action.ConcreteAction[T]
	IsPaginated() bool
	GetPaginationOptions() PaginationOptions
	GetFilters() *collections.OrderedMap[string, Filters]
	GetFilterList() []Filters
	GetSort() []Sort
	HasABulkAction() bool
}

type BaseTable[T any] struct {
	Columns     *collections.OrderedMap[string, Column]
	BulkActions []*action.ConcreteAction[T]
	Sort        []Sort
	Filters     *collections.OrderedMap[string, Filters]
	Pagination  PaginationOptions
	Paginate    bool
}

type Sort struct {
	Column    string
	Direction enum.SortIconDirection
}

type PaginationOptions struct {
	PerPage int
	Page    int
}

func NewTable[T any](schema ...Column) *BaseTable[T] {
	bt := &BaseTable[T]{
		Columns:     collections.NewOrderedMap[string, Column](),
		BulkActions: make([]*action.ConcreteAction[T], 0),
		Filters:     collections.NewOrderedMap[string, Filters](),
		Sort:        make([]Sort, 0),
	}
	bt.SetColumns(schema...)
	return bt
}

func (t *BaseTable[T]) GetColumns() *collections.OrderedMap[string, Column] {
	return t.Columns
}

func (t *BaseTable[T]) GetColumnList() []Column {
	return t.Columns.Values()
}

func (t *BaseTable[T]) SetColumns(schema ...Column) *BaseTable[T] {
	for _, column := range schema {
		t.Columns.Set(column.GetKey(), column)
	}
	return t
}

func (t *BaseTable[T]) GetBulkActions() []*action.ConcreteAction[T] {
	return t.BulkActions
}

func (t *BaseTable[T]) SetBulkActions(actions ...*action.ConcreteAction[T]) *BaseTable[T] {
	t.BulkActions = actions
	return t
}

func (t *BaseTable[T]) IsPaginated() bool {
	return t.Paginate
}

func (t *BaseTable[T]) SetPaginationOptions(options PaginationOptions) *BaseTable[T] {
	t.Pagination = options
	return t
}

func (t *BaseTable[T]) GetPaginationOptions() PaginationOptions {
	return t.Pagination
}

func (t *BaseTable[T]) SetPaginate(paginate bool) *BaseTable[T] {
	t.Paginate = paginate
	return t
}

func (t *BaseTable[T]) GetFilters() *collections.OrderedMap[string, Filters] {
	return t.Filters
}

func (t *BaseTable[T]) GetFilterList() []Filters {
	return t.Filters.Values()
}

func (t *BaseTable[T]) SetFilters(filters ...Filters) *BaseTable[T] {
	for _, filter := range filters {
		t.Filters.Set(filter.GetField().GetName(), filter)
	}
	return t
}

func (t *BaseTable[T]) GetSort() []Sort {
	return t.Sort
}

func (t *BaseTable[T]) HasABulkAction() bool {
	return len(t.BulkActions) > 0
}

func (t *BaseTable[T]) GetColumnNames() []string {
	return t.GetColumns().Keys()
}
