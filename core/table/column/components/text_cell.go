package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

type TextColumnCellResolvable[T core.Model] struct {
}

func (tccr *TextColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCellContext[T]) *TextColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*TextColumnCellResolvable[T], *TextColumnCellConcrete, *ctxDriver.TableCellContext[T]](
		ctx, resolvers.TextColumnResolver, tccr,
	)
}

type TextColumnCellConcrete struct{}
