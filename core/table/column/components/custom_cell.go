package components

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxDriver"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type CustomColumnCellResolvable[T core.Model] struct {
	TemplComponent tools.Resolvable[*ctxDriver.TableCell[T], templ.Component]
}

func (ccr *CustomColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *CustomColumnCellConcrete {
	return registry.MustResolveConcreteWithContext[*CustomColumnCellResolvable[T], *CustomColumnCellConcrete, *ctxDriver.TableCell[T]](
		ctx, resolvers.CustomColumnResolver, ccr,
	)
}

type CustomColumnCellConcrete struct {
	TemplComponent templ.Component
}
