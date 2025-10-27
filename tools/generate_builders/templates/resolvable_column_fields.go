package templates

var ResolvableColumnTemplate = `
// GENERATED METHODS - DO NOT EDIT MANUALLY

func (tcr *{{.Name}}Resolvable[T]) State(value string) *{{.Name}}Resolvable[T] {
	tcr.StateCallbackFn = func(val string, ctx *context.TableCellContext[T]) string {
		return value
	}
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) StateFn(fn func(value string, ctx *context.TableCellContext[T]) string) *{{.Name}}Resolvable[T] {
	tcr.StateCallbackFn = fn
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) CellAttributes(attrs templ.Attributes) *{{.Name}}Resolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, attrs)
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) CellAttributesFn(fn func(ctx *context.TableCellContext[T]) templ.Attributes) *{{.Name}}Resolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, fn)
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) Label(label string) *{{.Name}}Resolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, label)
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) LabelFn(fn func(ctx *context.ColumnContext) string) *{{.Name}}Resolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, fn)
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) Sortable() *{{.Name}}Resolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) SortableFn(fn func(ctx *context.ColumnContext) bool) *{{.Name}}Resolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, fn)
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) Searchable() *{{.Name}}Resolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) SearchableFn(fn func(ctx *context.ColumnContext) bool) *{{.Name}}Resolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, fn)
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) GormSortQuery(fn func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *{{.Name}}Resolvable[T] {
	tcr.GormSortQueryFn = fn
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) GormSearchQuery(fn func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *{{.Name}}Resolvable[T] {
	tcr.GormSearchQueryFn = fn
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) ArraySortQuery(fn func(items []T, ctx *context.ColumnSortQueryContext) []T) *{{.Name}}Resolvable[T] {
	tcr.ArraySortQueryFn = fn
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) ArraySearchQuery(fn func(items []T, ctx *context.ColumnSearchQueryContext) []T) *{{.Name}}Resolvable[T] {
	tcr.ArraySearchQueryFn = fn
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) ApiSortQuery(fn func(params map[string]string, ctx *context.ColumnSortQueryContext)) *{{.Name}}Resolvable[T] {
	tcr.ApiSortQueryFn = fn
	return tcr
}

func (tcr *{{.Name}}Resolvable[T]) ApiSearchQuery(fn func(params map[string]string, ctx *context.ColumnSearchQueryContext)) *{{.Name}}Resolvable[T] {
	tcr.ApiSearchQueryFn = fn
	return tcr
}



/ END GENERATED METHODS
`
