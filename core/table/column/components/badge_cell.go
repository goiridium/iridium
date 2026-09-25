package components

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/tools"
)

type BadgeColumnCellResolvable[T core.Model] struct {
	PrefixIconObj  tools.Resolvable[*ctxDriver.TableCell[T], *icon.Icon]
	PostfixIconObj tools.Resolvable[*ctxDriver.TableCell[T], *icon.Icon]
	VariantStr     tools.Resolvable[*ctxDriver.TableCell[T], config.BadgeVariant]
	CustomColorStr tools.Resolvable[*ctxDriver.TableCell[T], string]
}

func (bccr *BadgeColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *BadgeColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *ctxDriver.TableCell[T]](
		ctx, resolvers.BadgeColumnResolver, bccr,
	)
}

type BadgeColumnCellConcrete struct {
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	VariantStr     config.BadgeVariant
	CustomColorStr string
}
