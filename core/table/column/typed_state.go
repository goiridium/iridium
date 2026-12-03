package column

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/types"
)

// StateValue is a type a column's StateFnAs callback may read a cell's value
// as.
type StateValue = types.Value

// TypedState returns a cell state callback that reads the cell's value as an
// S for fn. A value that doesn't read as an S is shown as it is, without
// calling fn.
func TypedState[T core.Model, S StateValue](fn func(value S, ctx *ctxdriver.TableCell[T]) string) func(val string, ctx *ctxdriver.TableCell[T]) string {
	return func(val string, ctx *ctxdriver.TableCell[T]) string {
		typed, err := types.Parse[S]([]string{val})
		if err != nil {
			return val
		}
		return fn(typed, ctx)
	}
}
