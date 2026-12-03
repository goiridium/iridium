package columns

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type CustomColumnCellResolvable[T core.Model] struct {
	TemplComponent tools.Resolvable[*ctxdriver.TableCell[T], templ.Component]
}

func (ccr *CustomColumnCellResolvable[T]) Resolve(ctx *ctxdriver.TableCell[T]) *CustomColumnCellConcrete {
	return registry.MustResolveConcreteWithContext[*CustomColumnCellResolvable[T], *CustomColumnCellConcrete, *ctxdriver.TableCell[T]](
		ctx, resolvers.CustomColumnResolver, ccr,
	)
}

type CustomColumnCellConcrete struct {
	TemplComponent templ.Component
}
