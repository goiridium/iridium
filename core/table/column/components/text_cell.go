package components

import (
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
)

type TextColumnCellResolvable[T core.Model] struct {
}

func (tccr *TextColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *TextColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*TextColumnCellResolvable[T], *TextColumnCellConcrete, *ctxDriver.TableCell[T]](
		ctx, resolvers.TextColumnResolver, tccr,
	)
}

type TextColumnCellConcrete struct{}
