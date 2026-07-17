package fieldUtil

import (
	"fmt"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/types"
)

func FieldStateTypeConverter[T core.Model, Val types.StateValue](
	fn func(state Val, ctx *ctxForm.Field[T]) (Val, error),
) func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
		typedInput, err := ctxForm.ParseState[Val](ctx, state)
		if err != nil {
			return nil, fmt.Errorf("failed to parse state: %w", err)
		}

		// Call the user's typed function
		typedOutput, err := fn(typedInput, ctx)
		if err != nil {
			return nil, err
		}

		// Convert User's Typed Val -> internal []string
		// We use the ToStringArr method to serialize it back.
		return ctxForm.SerializeState(ctx, typedOutput)
	}
}

func DefaultValueFnTypeConverter[T core.Model, Val types.StateValue](
	fn func(ctx *ctxForm.Field[T]) Val,
) func(ctx *ctxForm.Field[T]) []string {
	return func(ctx *ctxForm.Field[T]) []string {
		value := fn(ctx)
		state, err := ctxForm.SerializeState(ctx, value)
		if err != nil {
			logger.Assert("DefaultValue: failed to serialize typed state: %v", err)
			return types.ToStringArr(value)
		}
		return state
	}
}
