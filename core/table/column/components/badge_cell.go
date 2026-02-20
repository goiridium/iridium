package components

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxPage"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/util"
)

type BadgeColumnCellResolvable[T core.Model] struct {
	PrefixIconObj  util.Resolvable[*ctxDriver.TableCell[T], *icon.Icon]
	PostfixIconObj util.Resolvable[*ctxDriver.TableCell[T], *icon.Icon]
	VariantStr     util.Resolvable[*ctxDriver.TableCell[T], config.BadgeVariant]
	CustomColorStr util.Resolvable[*ctxDriver.TableCell[T], string]
}

func (bccr *BadgeColumnCellResolvable[T]) Resolve(ctx *ctxPage.Field[T]) *BadgeColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *ctxPage.Field[T]](
		ctx, resolvers.BadgeColumnResolver, bccr,
	)
}

type BadgeColumnCellConcrete struct {
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	VariantStr     config.BadgeVariant
	CustomColorStr string
}
