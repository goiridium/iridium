package core

type Table[T any] interface {
	GetColumns() []Column
	GetHeaderActions() []*CoreAction[T]
	IsPaginated() bool
	GetPaginationOptions() PaginationOptions
	GetFilters() []Filters
}

type BaseTable[T any] struct {
	Columns       []Column
	HeaderActions []*CoreAction[T]
	Filters       []Filters
	Pagination    PaginationOptions
	Paginate      bool
}

type PaginationOptions struct {
	PerPage int
	Page    int
}

func NewTable[T any](schema ...Column) *BaseTable[T] {
	return &BaseTable[T]{
		Columns: schema,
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

func (t *BaseTable[T]) GetFilters() []Filters {
	return t.Filters
}

func (t *BaseTable[T]) SetFilters(filters ...Filters) *BaseTable[T] {
	t.Filters = filters
	return t
}
