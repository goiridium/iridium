package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column/components/config"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/iridiumgo/iridium-icons/icon"
)

type BadgeColumnCellResolvable[T core.Model] struct {
	PrefixIconObj  tools.Resolvable[*ctxDriver.TableCell[T], *icon.Icon]
	PostfixIconObj tools.Resolvable[*ctxDriver.TableCell[T], *icon.Icon]
	VariantStr     tools.Resolvable[*ctxDriver.TableCell[T], config.BadgeVariant]
	CustomColorStr tools.Resolvable[*ctxDriver.TableCell[T], string]
}

func (bccr *BadgeColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *BadgeColumnCellConcrete {
	return registry.MustResolveConcreteWithContext[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *ctxDriver.TableCell[T]](
		ctx, resolvers.BadgeColumnResolver, bccr,
	)
}

type BadgeColumnCellConcrete struct {
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	VariantStr     config.BadgeVariant
	CustomColorStr string
}
