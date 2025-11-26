package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type TextColumnCellResolvable[T core.Model] struct {
}

func (tccr *TextColumnCellResolvable[T]) Resolve(ctx *context.TableCellContext[T]) *TextColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*TextColumnCellResolvable[T], *TextColumnCellConcrete, *context.TableCellContext[T]](
		ctx, resolvers.TextColumnResolver, tccr,
	)
}

type TextColumnCellConcrete struct{}
