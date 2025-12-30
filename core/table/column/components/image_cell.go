package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/util"
)

type ImageColumnCellResolvable[T core.Model] struct {
	PathStr     util.Resolvable[*ctxDriver.TableCellContext[T], string]
	AltPathStr  util.Resolvable[*ctxDriver.TableCellContext[T], string]
	RoundedBool util.Resolvable[*ctxDriver.TableCellContext[T], bool]
}

func (iccr *ImageColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCellContext[T]) *ImageColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ImageColumnCellResolvable[T], *ImageColumnCellConcrete, *ctxDriver.TableCellContext[T]](
		ctx, resolvers.ImageColumnResolver, iccr,
	)
}

type ImageColumnCellConcrete struct {
	PathStr     string
	AltPathStr  string
	RoundedBool bool
}
