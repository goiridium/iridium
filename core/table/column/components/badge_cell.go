package components

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/util"
)

type BadgeColumnCellResolvable[T core.Model] struct {
	PrefixIconObj  util.Resolvable[*context.TableCellContext[T], *icon.Icon]
	PostfixIconObj util.Resolvable[*context.TableCellContext[T], *icon.Icon]
	VariantStr     util.Resolvable[*context.TableCellContext[T], config.BadgeVariant]
	CustomColorStr util.Resolvable[*context.TableCellContext[T], string]
}

func (bccr *BadgeColumnCellResolvable[T]) Resolve(ctx *context.FieldContext[T]) *BadgeColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *context.FieldContext[T]](
		ctx, resolvers.BadgeColumnResolver, bccr,
	)
}

type BadgeColumnCellConcrete struct {
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	VariantStr     config.BadgeVariant
	CustomColorStr string
}
