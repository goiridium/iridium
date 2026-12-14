package column

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/types"
)

// StateValue is a type a column's StateFnAs callback may read a cell's value
// as.
type StateValue = types.Value

// TypedState returns a cell state callback that reads the cell's value as an
// S for fn. A value that doesn't read as an S is shown as it is, without
// calling fn.
func TypedState[T core.Model, S StateValue](fn func(value S, ctx *ctxdriver.TableCell[T]) (string, error)) func(val string, ctx *ctxdriver.TableCell[T]) (string, error) {
	return func(val string, ctx *ctxdriver.TableCell[T]) (string, error) {
		typed, err := types.Parse[S]([]string{val})
		if err != nil {
			return val, nil
		}
		return fn(typed, ctx)
	}
}

// StateCallback is fn, the callback a column's setter (StateFn, StateFnAs)
// was given, as the column keeps it for its driver: an error fn returns fails
// the request (see tools.CallbackFailed) and the cell shows nothing, and once
// a callback has failed the request fn isn't called. It is nil when fn is.
func StateCallback[T core.Model](setter string, fn func(val string, ctx *ctxdriver.TableCell[T]) (string, error)) func(val string, ctx *ctxdriver.TableCell[T]) string {
	if fn == nil {
		return nil
	}
	return func(val string, ctx *ctxdriver.TableCell[T]) string {
		if tools.CallbackSkipped(ctx) {
			return ""
		}
		state, err := fn(val, ctx)
		if err != nil {
			_ = tools.CallbackFailed(ctx, setter, err)
			return ""
		}
		return state
	}
}
