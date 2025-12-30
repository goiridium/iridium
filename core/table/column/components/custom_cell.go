package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/util"
)

type CustomColumnCellResolvable[T core.Model] struct {
	TemplComponent util.Resolvable[*ctxDriver.TableCellContext[T], templ.Component]
}

func (ccr *CustomColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCellContext[T]) *CustomColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*CustomColumnCellResolvable[T], *CustomColumnCellConcrete, *ctxDriver.TableCellContext[T]](
		ctx, resolvers.CustomColumnResolver, ccr,
	)
}

type CustomColumnCellConcrete struct {
	TemplComponent templ.Component
}
