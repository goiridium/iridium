package core

import "iridium/enum"

type Table[T any] interface {
	GetColumns() []Column
	GetHeaderActions() []*CoreAction[T]
	IsPaginated() bool
	GetPaginationOptions() PaginationOptions
	GetFilters() map[string]Filters
	GetFilterList() []Filters
	GetSort() []Sort
}

type BaseTable[T any] struct {
	Columns       []Column
	HeaderActions []*CoreAction[T]
	Sort          []Sort
	Filters       map[string]Filters
	Pagination    PaginationOptions
	Paginate      bool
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
	return &BaseTable[T]{
		Columns:       schema,
		HeaderActions: make([]*CoreAction[T], 0),
		Filters:       make(map[string]Filters),
		Sort:          make([]Sort, 0),
	}
}

func (t *BaseTable[T]) GetColumns() []Column {
	return t.Columns
}

func (t *BaseTable[T]) SetColumns(schema ...Column) *BaseTable[T] {
	t.Columns = schema
	return t
}

func (t *BaseTable[T]) GetHeaderActions() []*CoreAction[T] {
	return t.HeaderActions
}

func (t *BaseTable[T]) SetHeaderActions(actions ...*CoreAction[T]) *BaseTable[T] {
	t.HeaderActions = actions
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

func (t *BaseTable[T]) GetFilters() map[string]Filters {
	return t.Filters
}

func (t *BaseTable[T]) GetFilterList() []Filters {
	var filters []Filters
	for _, filter := range t.Filters {
		filters = append(filters, filter)
	}
	return filters
}

func (t *BaseTable[T]) SetFilters(filters ...Filters) *BaseTable[T] {
	for _, filter := range filters {
		t.Filters[filter.GetField().GetName()] = filter
	}
	return t
}

func (t *BaseTable[T]) GetSort() []Sort {
	return t.Sort
}
