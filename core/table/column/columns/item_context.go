package columns

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

// itemContext is a cell's context for one item of its list: the item is its
// Value.
func itemContext[T core.Model](ctx *ctxdriver.TableCell[T], item string) *ctxdriver.TableCell[T] {
	own := *ctx
	own.Value = item
	return &own
}

// firstItemContext is the context of a cell that shows one value, the first of
// a list.
func firstItemContext[T core.Model](ctx *ctxdriver.TableCell[T]) *ctxdriver.TableCell[T] {
	if len(ctx.Values) < 2 {
		return ctx
	}
	return itemContext(ctx, ctx.Values[0])
}
