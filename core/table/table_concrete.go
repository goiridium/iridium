package table

import (
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
)

type ITable interface {
	GetSlug() string
	GetColumns() *collections.OrderedMap[string, column.IColumn]
	GetColumnList() []column.IColumn
	GetColumnNames() []string
	GetBulkActions() []action.IActionConcrete
	GetActions() []action.IActionConcrete
	IsPaginated() bool
	IsInfiniteScroll() bool
	GetPaginationOptions() PaginationOptions
	GetFilters() *collections.OrderedMap[string, filter.IFilters]
	GetFilterList() []filter.IFilters
	GetSort() []Sort
	HasABulkAction() bool
	HasOneSearchableField() bool
}

type TableConcrete struct {
	Slug               string
	ColumnsMap         *collections.OrderedMap[string, column.IColumn]
	BulkActionsArr     []action.IActionConcrete
	ActionsArr         []action.IActionConcrete
	SortArr            []Sort
	FiltersMap         *collections.OrderedMap[string, filter.IFilters]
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

func NewConcreteTable(schema ...column.IColumn) *TableConcrete {
	bt := &TableConcrete{
		ColumnsMap:     collections.NewOrderedMap[string, column.IColumn](),
		BulkActionsArr: make([]action.IActionConcrete, 0),
		ActionsArr:     make([]action.IActionConcrete, 0),
		FiltersMap:     collections.NewOrderedMap[string, filter.IFilters](),
		SortArr:        make([]Sort, 0),
	}
	bt.SetColumns(schema...)
	return bt
}

func (t *TableConcrete) GetColumns() *collections.OrderedMap[string, column.IColumn] {
	return t.ColumnsMap
}

func (t *TableConcrete) GetColumnList() []column.IColumn {
	return t.ColumnsMap.Values()
}

func (t *TableConcrete) SetColumns(schema ...column.IColumn) *TableConcrete {
	for _, column := range schema {
		t.ColumnsMap.Set(column.GetKey(), column)
	}
	return t
}

func (t *TableConcrete) GetBulkActions() []action.IActionConcrete {
	return t.BulkActionsArr
}

func (t *TableConcrete) SetBulkActions(actions ...action.IActionConcrete) *TableConcrete {
	t.BulkActionsArr = actions
	return t
}

func (t *TableConcrete) IsPaginated() bool {
	return t.PaginateBool
}

func (t *TableConcrete) SetPaginationOptions(options PaginationOptions) *TableConcrete {
	t.PaginationOptions = options
	return t
}

func (t *TableConcrete) GetPaginationOptions() PaginationOptions {
	return t.PaginationOptions
}

func (t *TableConcrete) SetPaginate(paginate bool) *TableConcrete {
	t.PaginateBool = paginate
	return t
}

func (t *TableConcrete) GetFilters() *collections.OrderedMap[string, filter.IFilters] {
	return t.FiltersMap
}

func (t *TableConcrete) GetFilterList() []filter.IFilters {
	return t.FiltersMap.Values()
}

func (t *TableConcrete) SetFilters(filters ...filter.IFilters) *TableConcrete {
	for _, filter := range filters {
		t.FiltersMap.Set(filter.GetField().GetName(), filter)
	}
	return t
}

func (t *TableConcrete) GetSort() []Sort {
	return t.SortArr
}

func (t *TableConcrete) HasABulkAction() bool {
	return len(t.BulkActionsArr) > 0
}

func (t *TableConcrete) GetColumnNames() []string {
	return t.GetColumns().Keys()
}

func (t *TableConcrete) HasOneSearchableField() bool {
	for _, field := range t.GetColumns().Values() {
		if field.GetSearchable() {
			return true
		}
	}
	return false
}

func (t *TableConcrete) GetActions() []action.IActionConcrete {
	return t.ActionsArr
}

func (t *TableConcrete) IsInfiniteScroll() bool {
	return t.InfiniteScrollBool
}

func (t *TableConcrete) GetSlug() string {
	return t.Slug
}
