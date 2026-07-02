package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

type ColumConcrete[T core.Model] struct {
	ColumnCellResolvable[T]
	Key                 string
	RelationshipNameStr string
	LabelStr            string
	TooltipStr          string
	SortableBool        bool
	SearchableBool      bool
	ToggleableBool      bool
	HiddenByDefaultBool bool
	ResizeableBool      bool
	MaxTextWidthPxInt   int
	WidthStr            string
	ColumnAttributesMap templ.Attributes

	// Driver-specific query functions
	SortQueryFn                any
	SearchQueryFn              any
	UsingCustomSearchQueryBool bool
	UsingCustomSortQueryBool   bool
}

func NewColumn[T core.Model](key string) *ColumConcrete[T] {
	col := &ColumConcrete[T]{
		Key:            key,
		LabelStr:       key,
		SortableBool:   true,
		SearchableBool: false,
		WidthStr:       "w-4",
	}

	// // Set default GORM queries
	// col.GormSortQueryFn = func(query *gorm.DB, ctx *ctxDriver.ColumnSortQueryContext) {
	//	query.Order(ctx.Name + " " + ctx.Value.String())
	// }
	// col.GormSearchQueryFn = func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
	//	query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
	// }
	//
	// // Set default array queries
	// col.ArraySearchQueryFn = func(items []T, ctx *context.ColumnSearchQueryContext) []T {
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
	// }
	//
	// col.ArraySortQueryFn = func(items []T, ctx *ctxDriver.ColumnSortQueryContext) []T {
	//	// Return as-is, let the driver handle sorting
	//	return items
	// }
	//
	// // Set default API queries
	// col.ApiSearchQueryFn = func(params map[string]string, ctx *context.ColumnSearchQueryContext) {
	//	params[ctx.Name+"_search"] = ctx.Value
	// }
	//
	// col.ApiSortQueryFn = func(params map[string]string, ctx *ctxDriver.ColumnSortQueryContext) {
	//	params["sort"] = ctx.Name
	//	params["order"] = ctx.Value.String()
	// }

	return col
}

func (bc *ColumConcrete[T]) GetKey() string {
	return bc.Key
}

func (bc *ColumConcrete[T]) GetRelationshipName() string {
	return bc.RelationshipNameStr
}

func (bc *ColumConcrete[T]) GetLabel() string {
	return bc.LabelStr
}

func (bc *ColumConcrete[T]) GetTooltip() string {
	return bc.TooltipStr
}

func (bc *ColumConcrete[T]) GetWidth() string {
	return bc.WidthStr
}

func (bc *ColumConcrete[T]) GetAttributes() templ.Attributes {
	return bc.ColumnAttributesMap
}

func (bc *ColumConcrete[T]) IsSearchable() bool {
	return bc.SearchableBool || bc.UsingCustomSearchQueryBool
}

func (bc *ColumConcrete[T]) IsToggleable() bool {
	return bc.ToggleableBool
}

func (bc *ColumConcrete[T]) IsHiddenByDefault() bool {
	return bc.HiddenByDefaultBool
}

func (bc *ColumConcrete[T]) IsSortable() bool {
	return bc.SortableBool
}

func (bc *ColumConcrete[T]) IsResizeable() bool {
	return bc.ResizeableBool
}

func (bc *ColumConcrete[T]) GetMaxTextWidth() int {
	return bc.MaxTextWidthPxInt
}

// GORM query getters
func (bc *ColumConcrete[T]) GetSearchQuery() any {
	return bc.SearchQueryFn
}

func (bc *ColumConcrete[T]) GetSortQuery() any {
	return bc.SortQueryFn
}

func (bc *ColumConcrete[T]) UsingCustomSearchQuery() bool {
	return bc.UsingCustomSearchQueryBool
}

func (bc *ColumConcrete[T]) UsingCustomSortQuery() bool {
	return bc.UsingCustomSortQueryBool
}

// Resolver

func (bc *ColumConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) *ColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumConcrete[T], *ColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.BaseColumnResolver, bc,
	)
}
