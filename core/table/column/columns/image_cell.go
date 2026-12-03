package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type ImageColumnCellResolvable[T core.Model] struct {
	PathStr     tools.Resolvable[*ctxdriver.TableCell[T], string]
	AltPathStr  tools.Resolvable[*ctxdriver.TableCell[T], string]
	RoundedBool tools.Resolvable[*ctxdriver.TableCell[T], bool]
}

func (iccr *ImageColumnCellResolvable[T]) Resolve(ctx *ctxdriver.TableCell[T]) *ImageColumnCellConcrete {
	return registry.MustResolveConcreteWithContext[*ImageColumnCellResolvable[T], *ImageColumnCellConcrete, *ctxdriver.TableCell[T]](
		ctx, resolvers.ImageColumnResolver, iccr,
	)
}

type ImageColumnCellConcrete struct {
	PathStr     string
	AltPathStr  string
	RoundedBool bool
}
