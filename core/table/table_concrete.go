package table

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/enum"
	coreRoutes "github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/config"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/tools"
)

type ITable[T core.Model] interface {
	GetSlug() string
	GetColumns() *collections.OrderedMap[string, column.IColumnConcrete[T]]
	GetColumnList() []column.IColumnConcrete[T]
	GetColumnNames() []string
	GetBulkActions() []actions.IActionConcrete
	GetActions() []actions.IActionConcrete
	IsPaginated() bool
	IsInfiniteScroll() bool
	GetPaginationOptions() PaginationOptions
	GetFilters() *collections.OrderedMap[string, filters.ITableFilter[T]]
	GetFilterList() []filters.ITableFilter[T]
	GetSort() []Sort
	HasABulkAction() bool
	HasOneSearchableField() bool
}

type TableConcrete[T core.Model] struct {
	Slug                           string
	ColumnsMap                     *collections.OrderedMap[string, column.IColumnConcrete[T]]
	HeaderActionsArr               []actions.IActionConcrete
	BulkActionsArr                 []actions.IActionConcrete
	ActionsArr                     []actions.IActionResolvable[T]
	GroupedActions                 *tableactions.RowGroupedActionsResolvable[T]
	SortArr                        []Sort
	MultiSortBool                  bool
	FiltersMap                     *collections.OrderedMap[string, filters.ITableFilter[T]]
	PaginationPerPageArr           []uint
	PaginationStyleStr             config.PaginationStyle
	InfiniteScrollBool             bool
	InfiniteScrollingBottomBarBool bool
	ClickURLStr                    tools.Resolvable[*ctxdriver.TableRow[T], string]
	ClickRecordPageTarget          coreRoutes.RecordURLTarget
	ClickToSelectBool              bool
	// RowClickActionResolvable, when non-nil, is resolved per-row to produce
	// the attributes that drive the row's single-click behaviour.
	RowClickActionResolvable actions.IActionResolvable[T]
	// DoubleClickActionResolvable, when non-nil, is resolved per-row to produce
	// the attributes for the row's independent double-click behaviour.
	DoubleClickActionResolvable actions.IActionResolvable[T]
	BulkActionPositionStr       config.BulkActionsPosition
	ActiveFilterPositionStr     config.ActiveFilterPosition
	GroupedActionPositionStr    config.GroupedActionsPosition
	DensityStr                  config.TableDensity
	RightClickContextMenuBool   bool
	DragSelectRowsBool          bool
	LiveBool                    bool
	LivePulseBool               bool
	PollMsInt                   int
	SearchDebounceMsInt         int
}

type Sort struct {
	Column    string
	Direction enum.SortIconDirection
}

type PaginationOptions struct {
	PerPage int
	Page    int
}

func NewTableConcrete[T core.Model](schema ...column.IColumnConcrete[T]) *TableConcrete[T] {
	bt := &TableConcrete[T]{
		PaginationPerPageArr:    []uint{10, 25, 50},
		ColumnsMap:              collections.NewOrderedMap[string, column.IColumnConcrete[T]](),
		BulkActionsArr:          make([]actions.IActionConcrete, 0),
		ActionsArr:              make([]actions.IActionResolvable[T], 0),
		FiltersMap:              collections.NewOrderedMap[string, filters.ITableFilter[T]](),
		SortArr:                 make([]Sort, 0),
		MultiSortBool:           true,
		LivePulseBool:           true,
		BulkActionPositionStr:   config.BulkActionsHeader,
		ActiveFilterPositionStr: config.ActiveFilterHeader,
	}
	bt.SetColumns(schema...)
	return bt
}

func (t *TableConcrete[T]) GetColumns() *collections.OrderedMap[string, column.IColumnConcrete[T]] {
	return t.ColumnsMap
}

func (t *TableConcrete[T]) GetColumnList() []column.IColumnConcrete[T] {
	return t.ColumnsMap.Values()
}

func (t *TableConcrete[T]) SetColumns(schema ...column.IColumnConcrete[T]) *TableConcrete[T] {
	for _, column := range schema {
		t.ColumnsMap.Set(column.GetKey(), column)
	}
	return t
}

func (t *TableConcrete[T]) GetBulkActions() []actions.IActionConcrete {
	return t.BulkActionsArr
}

func (t *TableConcrete[T]) SetBulkActions(actions ...actions.IActionConcrete) *TableConcrete[T] {
	t.BulkActionsArr = actions
	return t
}

func (t *TableConcrete[T]) IsPaginated() bool {
	return t.PaginationStyleStr != config.PaginationStyleNone
}

func (t *TableConcrete[T]) GetFilters() *collections.OrderedMap[string, filters.ITableFilter[T]] {
	return t.FiltersMap
}

func (t *TableConcrete[T]) GetFilterList() []filters.ITableFilter[T] {
	return t.FiltersMap.Values()
}

func (t *TableConcrete[T]) SetFilters(filters ...filters.ITableFilter[T]) *TableConcrete[T] {
	for _, filter := range filters {
		t.FiltersMap.Set(filter.GetKey(), filter)
	}
	return t
}

func (t *TableConcrete[T]) GetSort() []Sort {
	return t.SortArr
}

func (t *TableConcrete[T]) HasABulkAction() bool {
	return len(t.BulkActionsArr) > 0
}

// rowsAreSelectable reports whether the table has a use for selected rows.
func (t *TableConcrete[T]) rowsAreSelectable() bool {
	return t.HasABulkAction() || t.ClickToSelectBool
}

func (t *TableConcrete[T]) GetColumnNames() []string {
	return t.GetColumns().Keys()
}

func (t *TableConcrete[T]) HasOneSearchableField() bool {
	for _, field := range t.GetColumns().Values() {
		if field.IsSearchable() {
			return true
		}
	}
	return false
}

func (t *TableConcrete[T]) GetActions() []actions.IActionResolvable[T] {
	return t.ActionsArr
}

func (t *TableConcrete[T]) IsInfiniteScroll() bool {
	return t.InfiniteScrollBool
}

func (t *TableConcrete[T]) GetSlug() string {
	return t.Slug
}
