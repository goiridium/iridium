package components

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
)

type BadgeColumnConcrete[T any] struct {
	column.ColumConcrete[T]
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	VariantStr     config.BadgeVariant
	CustomColorStr string
}

func (b *BadgeColumnConcrete[T]) GetBadgeClasses() string {
	if b.VariantStr == "" {
		return string(config.BadgePrimary)
	}
	return string(b.VariantStr)
}

func (bcc *BadgeColumnConcrete[T]) Resolve(ctx *context.TableCellContext[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*BadgeColumnConcrete[T], *BadgeColumnInstance[T], *context.TableCellContext[T]](
		ctx, resolvers.BadgeColumnResolver, bcc,
	)
}
