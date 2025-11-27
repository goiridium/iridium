package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type ColumConcrete[T core.Model, SearchQuery any, SortQuery any] struct {
	ColumnCellResolvable[T]
	Key            string
	LabelStr       string
	SortableBool   bool
	SearchableBool bool
	WidthStr       string
	AttributesMap  templ.Attributes

	// Driver-specific query functions
	SortQueryFn   SortQuery
	SearchQueryFn SearchQuery
}

func NewColumn[T core.Model, SearchQuery any, SortQuery any](key string) *ColumConcrete[T, SearchQuery, SortQuery] {
	col := &ColumConcrete[T, SearchQuery, SortQuery]{
		Key:            key,
		LabelStr:       key,
		SortableBool:   true,
		SearchableBool: false,
		WidthStr:       "w-4",
	}

	//// Set default GORM queries
	//col.GormSortQueryFn = func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
	//	query.Order(ctx.Name + " " + ctx.Value.String())
	//}
	//col.GormSearchQueryFn = func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
	//	query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
	//}
	//
	//// Set default array queries
	//col.ArraySearchQueryFn = func(items []T, ctx *context.ColumnSearchQueryContext) []T {
	//	var filtered []T
	//	searchLower := strings.ToLower(ctx.Value)
	//
	//	for _, item := range items {
	//		itemValue := reflect.ValueOf(item)
	//		if itemValue.Kind() == reflect.Ptr {
	//			itemValue = itemValue.Elem()
	//		}
	//
	//		field := itemValue.FieldByName(ctx.Name)
	//		if field.IsValid() {
	//			fieldStr := strings.ToLower(fmt.Sprintf("%v", field.Interface()))
	//			if strings.Contains(fieldStr, searchLower) {
	//				filtered = append(filtered, item)
	//			}
	//		}
	//	}
	//
	//	return filtered
	//}
	//
	//col.ArraySortQueryFn = func(items []T, ctx *context.ColumnSortQueryContext) []T {
	//	// Return as-is, let the driver handle sorting
	//	return items
	//}
	//
	//// Set default API queries
	//col.ApiSearchQueryFn = func(params map[string]string, ctx *context.ColumnSearchQueryContext) {
	//	params[ctx.Name+"_search"] = ctx.Value
	//}
	//
	//col.ApiSortQueryFn = func(params map[string]string, ctx *context.ColumnSortQueryContext) {
	//	params["sort"] = ctx.Name
	//	params["order"] = ctx.Value.String()
	//}

	return col
}

func (bc *ColumConcrete[T, SearchQuery, SortQuery]) GetKey() string {
	return bc.Key
}

func (bc *ColumConcrete[T, SearchQuery, SortQuery]) GetLabel() string {
	return bc.LabelStr
}

func (bc *ColumConcrete[T, SearchQuery, SortQuery]) GetWidth() string {
	return bc.WidthStr
}

func (bc *ColumConcrete[T, SearchQuery, SortQuery]) GetAttributes() templ.Attributes {
	return bc.AttributesMap
}

func (bc *ColumConcrete[T, SearchQuery, SortQuery]) IsSearchable() bool {
	return bc.SearchableBool
}

func (bc *ColumConcrete[T, SearchQuery, SortQuery]) IsSortable() bool {
	return bc.SortableBool
}

// GORM query getters
func (bc *ColumConcrete[T, SearchQuery, SortQuery]) GetSearchQuery() any {
	return bc.SearchQueryFn
}

func (bc *ColumConcrete[T, SearchQuery, SortQuery]) GetSortQuery() any {
	return bc.SearchableBool
}

// Resolver

func (bc *ColumConcrete[T, SearchQuery, SortQuery]) Resolve(ctx *context.TableCellContext[T]) *ColumnInstance[T, SearchQuery, SortQuery] {
	return bootstrap.MustResolveConcreteWithContext[*ColumConcrete[T, SearchQuery, SortQuery], *ColumnInstance[T, SearchQuery, SortQuery], *context.TableCellContext[T]](
		ctx, resolvers.BaseColumnResolver, bc,
	)
}
