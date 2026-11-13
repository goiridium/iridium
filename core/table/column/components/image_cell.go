package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type ImageColumnCellResolvable[T core.Model] struct {
	PathStr     tools.Resolvable[*ctxDriver.TableCell[T], string]
	AltPathStr  tools.Resolvable[*ctxDriver.TableCell[T], string]
	RoundedBool tools.Resolvable[*ctxDriver.TableCell[T], bool]
}

func (iccr *ImageColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *ImageColumnCellConcrete {
	return registry.MustResolveConcreteWithContext[*ImageColumnCellResolvable[T], *ImageColumnCellConcrete, *ctxDriver.TableCell[T]](
		ctx, resolvers.ImageColumnResolver, iccr,
	)
}

type ImageColumnCellConcrete struct {
	PathStr     string
	AltPathStr  string
	RoundedBool bool
}
