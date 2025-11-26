package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type ImageColumnCellResolvable[T core.Model] struct {
	PathStr     util.Resolvable[*context.TableCellContext[T], string]
	AltPathStr  util.Resolvable[*context.TableCellContext[T], string]
	RoundedBool util.Resolvable[*context.TableCellContext[T], bool]
}

func (iccr *ImageColumnCellResolvable[T]) Resolve(ctx *context.TableCellContext[T]) *ImageColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ImageColumnCellResolvable[T], *ImageColumnCellConcrete, *context.TableCellContext[T]](
		ctx, resolvers.ImageColumnResolver, iccr,
	)
}

type ImageColumnCellConcrete struct {
	PathStr     string
	AltPathStr  string
	RoundedBool bool
}
