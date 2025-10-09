package components

import (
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
	PrefixIconObj  util.Resolvable[*context.ColumnContext, *icon.Icon]
	PostfixIconObj util.Resolvable[*context.ColumnContext, *icon.Icon]
	VariantStr     util.Resolvable[*context.ColumnContext, config.BadgeVariant]
	CustomColorStr util.Resolvable[*context.ColumnContext, string]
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

func (bcr *BadgeColumnResolvable[T]) PrefixIconFn(fn func(ctx *context.ColumnContext) *icon.Icon) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.PrefixIconObj, fn)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) PostfixIcon(i *icon.Icon) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.PostfixIconObj, i)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) PostfixIconFn(fn func(ctx *context.ColumnContext) *icon.Icon) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.PostfixIconObj, fn)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) Variant(variant config.BadgeVariant) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.VariantStr, variant)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) VariantFn(fn func(ctx *context.ColumnContext) config.BadgeVariant) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.VariantStr, fn)
	return bcr
}

// CustomColor allows full CSS customization
// Example: "background-color: #ff0000; color: white; border-color: #cc0000;"
func (bcr *BadgeColumnResolvable[T]) CustomColor(style string) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.CustomColorStr, style)
	return bcr
}

func (bcr *BadgeColumnResolvable[T]) CustomColorFn(fn func(ctx *context.ColumnContext) string) *BadgeColumnResolvable[T] {
	util.SetFieldValue(&bcr.CustomColorStr, fn)
	return bcr
}

// Inherited

func (tcr *BadgeColumnResolvable[T]) Sortable() *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *BadgeColumnResolvable[T]) Searchable() *BadgeColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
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

func (tcr *BadgeColumnResolvable[T]) GetKey() string {
	return tcr.Key
}

func (tcr *BadgeColumnResolvable[T]) IsHidden() bool {
	return false
}

func (tcr *BadgeColumnResolvable[T]) Resolve(ctx *context.ColumnContext) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*BadgeColumnResolvable[T], *BadgeColumnConcrete[T], *context.ColumnContext](
		ctx, resolvers.BadgeColumnResolver, tcr,
	)
}
