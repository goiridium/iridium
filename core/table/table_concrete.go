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

type ConcreteTable struct {
	Slug               string
	ColumnsMap         *collections.OrderedMap[string, column.Column]
	BulkActionsArr     []action.IConcreteAction
	ActionsArr         []action.IConcreteAction
	SortArr            []Sort
	FiltersMap         *collections.OrderedMap[string, filter.Filters]
	PaginationOptions  PaginationOptions
	PaginateBool       bool
	InfiniteScrollBool bool
}

type Sort struct {
	Column    string
	Direction enum.SortIconDirection
}

type PaginationOptions struct {
	PerPage int
	Page    int
}

func NewConcreteTable(schema ...column.Column) *ConcreteTable {
	bt := &ConcreteTable{
		ColumnsMap:     collections.NewOrderedMap[string, column.Column](),
		BulkActionsArr: make([]action.IConcreteAction, 0),
		ActionsArr:     make([]action.IConcreteAction, 0),
		FiltersMap:     collections.NewOrderedMap[string, filter.Filters](),
		SortArr:        make([]Sort, 0),
	}
	bt.SetColumns(schema...)
	return bt
}

func (t *ConcreteTable) GetColumns() *collections.OrderedMap[string, column.Column] {
	return t.ColumnsMap
}

func (t *ConcreteTable) GetColumnList() []column.Column {
	return t.ColumnsMap.Values()
}

func (t *ConcreteTable) SetColumns(schema ...column.Column) *ConcreteTable {
	for _, column := range schema {
		t.ColumnsMap.Set(column.GetKey(), column)
	}
	return t
}

func (t *ConcreteTable) GetBulkActions() []action.IConcreteAction {
	return t.BulkActionsArr
}

func (t *ConcreteTable) SetBulkActions(actions ...action.IConcreteAction) *ConcreteTable {
	t.BulkActionsArr = actions
	return t
}

func (t *ConcreteTable) IsPaginated() bool {
	return t.PaginateBool
}

func (t *ConcreteTable) SetPaginationOptions(options PaginationOptions) *ConcreteTable {
	t.PaginationOptions = options
	return t
}

func (t *ConcreteTable) GetPaginationOptions() PaginationOptions {
	return t.PaginationOptions
}

func (t *ConcreteTable) SetPaginate(paginate bool) *ConcreteTable {
	t.PaginateBool = paginate
	return t
}

func (t *ConcreteTable) GetFilters() *collections.OrderedMap[string, filter.Filters] {
	return t.FiltersMap
}

func (t *ConcreteTable) GetFilterList() []filter.Filters {
	return t.FiltersMap.Values()
}

func (t *ConcreteTable) SetFilters(filters ...filter.Filters) *ConcreteTable {
	for _, filter := range filters {
		t.FiltersMap.Set(filter.GetField().GetName(), filter)
	}
	return t
}

func (t *ConcreteTable) GetSort() []Sort {
	return t.SortArr
}

func (t *ConcreteTable) HasABulkAction() bool {
	return len(t.BulkActionsArr) > 0
}

func (t *ConcreteTable) GetColumnNames() []string {
	return t.GetColumns().Keys()
}

func (t *ConcreteTable) HasOneSearchableField() bool {
	for _, field := range t.GetColumns().Values() {
		if field.GetSearchable() {
			return true
		}
	}
	return false
}

func (t *ConcreteTable) GetActions() []action.IConcreteAction {
	return t.ActionsArr
}

func (t *ConcreteTable) IsInfiniteScroll() bool {
	return t.InfiniteScrollBool
}

func (t *ConcreteTable) GetSlug() string {
	return t.Slug
}
