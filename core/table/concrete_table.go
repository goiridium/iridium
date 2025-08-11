package table

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/table/column"
	"github.com/asosick/iridium/core/table/filter"
)

type Table interface {
	GetSlug() string
	GetColumns() *collections.OrderedMap[string, column.Column]
	GetColumnList() []column.Column
	GetColumnNames() []string
	GetBulkActions() []action.IConcreteAction
	GetActions() []action.IConcreteAction
	IsPaginated() bool
	IsInfiniteScroll() bool
	GetPaginationOptions() PaginationOptions
	GetFilters() *collections.OrderedMap[string, filter.Filters]
	GetFilterList() []filter.Filters
	GetSort() []Sort
	HasABulkAction() bool
	HasOneSearchableField() bool
}

type ConcreteTable[T any] struct {
	Slug           string
	Columns        *collections.OrderedMap[string, column.Column]
	BulkActions    []action.IConcreteAction
	Actions        []action.IConcreteAction
	Sort           []Sort
	Filters        *collections.OrderedMap[string, filter.Filters]
	Pagination     PaginationOptions
	Paginate       bool
	InfiniteScroll bool
}

type Sort struct {
	Column    string
	Direction enum.SortIconDirection
}

type PaginationOptions struct {
	PerPage int
	Page    int
}

func NewConcreteTable[T any](schema ...column.Column) *ConcreteTable[T] {
	bt := &ConcreteTable[T]{
		Columns:     collections.NewOrderedMap[string, column.Column](),
		BulkActions: make([]action.IConcreteAction, 0),
		Actions:     make([]action.IConcreteAction, 0),
		Filters:     collections.NewOrderedMap[string, filter.Filters](),
		Sort:        make([]Sort, 0),
	}
	bt.SetColumns(schema...)
	return bt
}

func (t *ConcreteTable[T]) GetColumns() *collections.OrderedMap[string, column.Column] {
	return t.Columns
}

func (t *ConcreteTable[T]) GetColumnList() []column.Column {
	return t.Columns.Values()
}

func (t *ConcreteTable[T]) SetColumns(schema ...column.Column) *ConcreteTable[T] {
	for _, column := range schema {
		t.Columns.Set(column.GetKey(), column)
	}
	return t
}

func (t *ConcreteTable[T]) GetBulkActions() []action.IConcreteAction {
	return t.BulkActions
}

func (t *ConcreteTable[T]) SetBulkActions(actions ...action.IConcreteAction) *ConcreteTable[T] {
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

func (t *ConcreteTable[T]) GetFilters() *collections.OrderedMap[string, filter.Filters] {
	return t.Filters
}

func (t *ConcreteTable[T]) GetFilterList() []filter.Filters {
	return t.Filters.Values()
}

func (t *ConcreteTable[T]) SetFilters(filters ...filter.Filters) *ConcreteTable[T] {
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

func (t *ConcreteTable[T]) GetActions() []action.IConcreteAction {
	return t.Actions
}

func (t *ConcreteTable[T]) IsInfiniteScroll() bool {
	return t.InfiniteScroll
}

func (t *ConcreteTable[T]) GetSlug() string {
	return t.Slug
}
