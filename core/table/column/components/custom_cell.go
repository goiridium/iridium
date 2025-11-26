package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type CustomColumnCellResolvable[T core.Model] struct {
	TemplComponent util.Resolvable[*context.TableCellContext[T], templ.Component]
}

func (ccr *CustomColumnCellResolvable[T]) Resolve(ctx *context.TableCellContext[T]) *CustomColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*CustomColumnCellResolvable[T], *CustomColumnCellConcrete, *context.TableCellContext[T]](
		ctx, resolvers.CustomColumnResolver, ccr,
	)
}

type CustomColumnCellConcrete struct {
	TemplComponent templ.Component
}
