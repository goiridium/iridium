package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/tools"
)

type ColumnCellResolvable[T core.Model] struct {
	StateCallbackFn func(val string, ctx *ctxDriver.TableCell[T]) string
	// CellAttributesMap is a map of attributes that are applied to the cell's <tr> tag
	CellAttributesMap tools.Resolvable[*ctxDriver.TableCell[T], templ.Attributes]
	// ComponentAttributeMap is a map of attributes that are applied to the component itself. This is similar to
	// how form's have their Attributes. For example, providing a style attribute here will apply it directly
	// to a badge's span tag (if column is a BadgeColumn). This is a more targeted set of attributes, than CellAttributesMap
	ComponentAttributeMap tools.Resolvable[*ctxDriver.TableCell[T], templ.Attributes]
}

func (ccr *ColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *ColumnCellConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.TableCellResolver, ccr,
	)
}

func (ccr *ColumnCellResolvable[T]) GetStateCallback() func(val string, ctx *ctxDriver.TableCell[T]) string {
	return ccr.StateCallbackFn
}

type ColumnCellConcrete[T core.Model] struct {
	StateFn               func(val string, ctx *ctxDriver.TableCell[T]) string
	CellAttributesMap     templ.Attributes
	ComponentAttributeMap templ.Attributes
}
