package fieldutil

import (
	"fmt"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/types"
)

// StateParseError means a typed field callback could not read the field's
// value as its Go type ("abc" or 300 for an int8). The value is the user's
// input, so the form reports it on the field rather than failing the request.
type StateParseError struct {
	Err error
}

func (e *StateParseError) Error() string { return fmt.Sprintf("failed to parse state: %v", e.Err) }

func (e *StateParseError) Unwrap() error { return e.Err }

func FieldStateTypeConverter[T core.Model, Val types.Value](
	fn func(state Val, ctx *ctxform.Field[T]) (Val, error),
) func(state []string, ctx *ctxform.Field[T]) ([]string, error) {
	return func(state []string, ctx *ctxform.Field[T]) ([]string, error) {
		typedInput, err := ctxform.ParseState[Val](ctx, state)
		if err != nil {
			return nil, &StateParseError{Err: err}
		}

		// Call the user's typed function
		typedOutput, err := fn(typedInput, ctx)
		if err != nil {
			return nil, err
		}

		// Convert User's Typed Val -> internal []string
		// We use the ToStringArr method to serialize it back.
		return ctxform.SerializeState(ctx, typedOutput)
	}
}

// DefaultValueFnTypeConverter turns a DefaultValueFn callback, which returns
// the field's typed value, into one that returns its state. An error fn
// returns is the state's.
func DefaultValueFnTypeConverter[T core.Model, Val types.Value](
	fn func(ctx *ctxform.Field[T]) (Val, error),
) func(ctx *ctxform.Field[T]) ([]string, error) {
	return func(ctx *ctxform.Field[T]) ([]string, error) {
		value, err := fn(ctx)
		if err != nil {
			return nil, err
		}
		state, err := ctxform.SerializeState(ctx, value)
		if err != nil {
			logger.Assert("DefaultValue: failed to serialize typed state: %v", err)
			return types.ToStringArr(value), nil
		}
		return state, nil
	}
}
