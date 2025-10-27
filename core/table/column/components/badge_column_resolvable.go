package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/util"
)

type BadgeColumnResolvable[T any] struct {
	column.ColumnResolvable[T]
	BadgeColumnCellResolvable[T]
}

func NewBadgeColumnResolvable[T any](name string) *BadgeColumnResolvable[T] {
	return &BadgeColumnResolvable[T]{
		ColumnResolvable: *column.NewResolvableColumn[T](name),
	}
}

// Local

func (bcr *BadgeColumnResolvable[T]) PrefixIcon(i *icon.Icon) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.PrefixIconObj, i)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) PrefixIconFn(fn func(ctx *context.TableCellContext[T]) *icon.Icon) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.PrefixIconObj, fn)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) PostfixIcon(i *icon.Icon) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.PostfixIconObj, i)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) PostfixIconFn(fn func(ctx *context.TableCellContext[T]) *icon.Icon) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.PostfixIconObj, fn)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) Variant(variant config.BadgeVariant) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.VariantStr, variant)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) VariantFn(fn func(ctx *context.TableCellContext[T]) config.BadgeVariant) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.VariantStr, fn)
	return bcr
}

// CustomColor allows full CSS customization
// Example: "background-color: #ff0000; color: white; border-color: #cc0000;"
func (bcr *BadgeColumnResolvable[T]) CustomColor(style string) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.CustomColorStr, style)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) CustomColorFn(fn func(ctx *context.TableCellContext[T]) string) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.CustomColorStr, fn)
	return bcr
}

func (tcr *BadgeColumnResolvable[T]) Resolve(ctx *context.ColumnContext) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*BadgeColumnResolvable[T], *BadgeColumnConcrete[T], *context.ColumnContext](
		ctx, resolvers.BadgeColumnResolver, tcr,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY

func (tcr *BadgeColumnResolvable[T]) State(value string) *BadgeColumnResolvable[T] {
	tcr.StateCallbackFn = func(val string, ctx *context.TableCellContext[T]) string {
		return value
	}
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) StateFn(fn func(value string, ctx *context.TableCellContext[T]) string) *BadgeColumnResolvable[T] {
	tcr.StateCallbackFn = fn
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) CellAttributes(attrs templ.Attributes) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, attrs)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) CellAttributesFn(fn func(ctx *context.TableCellContext[T]) templ.Attributes) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, fn)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) Label(label string) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, label)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) LabelFn(fn func(ctx *context.ColumnContext) string) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, fn)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) Sortable() *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) SortableFn(fn func(ctx *context.ColumnContext) bool) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, fn)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) Searchable() *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) SearchableFn(fn func(ctx *context.ColumnContext) bool) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, fn)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) GormSortQuery(fn func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *BadgeColumnResolvable[T] {
	tcr.GormSortQueryFn = fn
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) GormSearchQuery(fn func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *BadgeColumnResolvable[T] {
	tcr.GormSearchQueryFn = fn
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) ArraySortQuery(fn func(items []T, ctx *context.ColumnSortQueryContext) []T) *BadgeColumnResolvable[T] {
	tcr.ArraySortQueryFn = fn
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) ArraySearchQuery(fn func(items []T, ctx *context.ColumnSearchQueryContext) []T) *BadgeColumnResolvable[T] {
	tcr.ArraySearchQueryFn = fn
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) ApiSortQuery(fn func(params map[string]string, ctx *context.ColumnSortQueryContext)) *BadgeColumnResolvable[T] {
	tcr.ApiSortQueryFn = fn
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) ApiSearchQuery(fn func(params map[string]string, ctx *context.ColumnSearchQueryContext)) *BadgeColumnResolvable[T] {
	tcr.ApiSearchQueryFn = fn
	return tcr
}

// END GENERATED METHODS
