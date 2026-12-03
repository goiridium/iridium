package columns

import (
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type BadgeColumnCellResolvable[T core.Model] struct {
	PrefixIconObj  tools.Resolvable[*ctxdriver.TableCell[T], *icon.Icon]
	PostfixIconObj tools.Resolvable[*ctxdriver.TableCell[T], *icon.Icon]
	VariantStr     tools.Resolvable[*ctxdriver.TableCell[T], config.BadgeVariant]
	CustomColorStr tools.Resolvable[*ctxdriver.TableCell[T], string]
}

func (bccr *BadgeColumnCellResolvable[T]) Resolve(ctx *ctxdriver.TableCell[T]) *BadgeColumnCellConcrete {
	return registry.MustResolveConcreteWithContext[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *ctxdriver.TableCell[T]](
		ctx, resolvers.BadgeColumnResolver, bccr,
	)
}

type BadgeColumnCellConcrete struct {
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	VariantStr     config.BadgeVariant
	CustomColorStr string
}
