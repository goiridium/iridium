package table

import (
	"iridium/core/action"
	"iridium/core/collections"
	"iridium/core/context"
	"iridium/core/enum"
)

type Table[T any] interface {
	GetColumns() *collections.OrderedMap[string, Column]
	GetColumnList() []Column
	GetColumnNames() []string
	GetBulkActions() []action.ConcreteAction[context.RecordActionContext[T]]
	GetActions() []action.ConcreteAction[context.RecordActionContext[T]]
	IsPaginated() bool
	GetPaginationOptions() PaginationOptions
	GetFilters() *collections.OrderedMap[string, Filters]
	GetFilterList() []Filters
	GetSort() []Sort
	HasABulkAction() bool
	HasOneSearchableField() bool
}

type ConcreteTable[T any] struct {
	Columns     *collections.OrderedMap[string, Column]
	BulkActions []action.ConcreteAction[context.RecordActionContext[T]]
	Actions     []action.ConcreteAction[context.RecordActionContext[T]]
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

func NewConcreteTable[T any](schema ...Column) *ConcreteTable[T] {
	bt := &ConcreteTable[T]{
		Columns:     collections.NewOrderedMap[string, Column](),
		BulkActions: make([]action.ConcreteAction[context.RecordActionContext[T]], 0),
		Actions:     make([]action.ConcreteAction[context.RecordActionContext[T]], 0),
		Filters:     collections.NewOrderedMap[string, Filters](),
		Sort:        make([]Sort, 0),
	}
	bt.SetColumns(schema...)
	return bt
}

func (t *ConcreteTable[T]) GetColumns() *collections.OrderedMap[string, Column] {
	return t.Columns
}

func (t *ConcreteTable[T]) GetColumnList() []Column {
	return t.Columns.Values()
}

func (t *ConcreteTable[T]) SetColumns(schema ...Column) *ConcreteTable[T] {
	for _, column := range schema {
		t.Columns.Set(column.GetKey(), column)
	}
	return t
}

func (t *ConcreteTable[T]) GetBulkActions() []action.ConcreteAction[context.RecordActionContext[T]] {
	return t.BulkActions
}

func (t *ConcreteTable[T]) SetBulkActions(actions ...action.ConcreteAction[context.RecordActionContext[T]]) *ConcreteTable[T] {
	t.BulkActions = actions
	return t
}

func (t *ConcreteTable[T]) IsPaginated() bool {
	return t.Paginate
}

func (t *ConcreteTable[T]) SetPaginationOptions(options PaginationOptions) *ConcreteTable[T] {
	t.Pagination = options
	return t
}

func (t *ConcreteTable[T]) GetPaginationOptions() PaginationOptions {
	return t.Pagination
}

func (t *ConcreteTable[T]) SetPaginate(paginate bool) *ConcreteTable[T] {
	t.Paginate = paginate
	return t
}

func (t *ConcreteTable[T]) GetFilters() *collections.OrderedMap[string, Filters] {
	return t.Filters
}

func (t *ConcreteTable[T]) GetFilterList() []Filters {
	return t.Filters.Values()
}

func (t *ConcreteTable[T]) SetFilters(filters ...Filters) *ConcreteTable[T] {
	for _, filter := range filters {
		t.Filters.Set(filter.GetField().GetName(), filter)
	}
	return t
}

func (t *ConcreteTable[T]) GetSort() []Sort {
	return t.Sort
}

func (t *ConcreteTable[T]) HasABulkAction() bool {
	return len(t.BulkActions) > 0
}

func (t *ConcreteTable[T]) GetColumnNames() []string {
	return t.GetColumns().Keys()
}

func (t *ConcreteTable[T]) HasOneSearchableField() bool {
	for _, field := range t.GetColumns().Values() {
		if field.GetSearchable() {
			return true
		}
	}
	return false
}

func (t *ConcreteTable[T]) GetActions() []action.ConcreteAction[context.RecordActionContext[T]] {
	return t.Actions
}
