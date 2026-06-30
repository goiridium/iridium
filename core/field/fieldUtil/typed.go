package fieldUtil

import (
	"fmt"
	"reflect"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/types"
)

func FieldStateTypeConverter[T core.Model, Val types.Value](
	fn func(state Val, ctx *ctxForm.Field[T]) (Val, error),
	skipEmptyValues ...bool,
) func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	var shouldSkipEmptyValues bool

	if len(skipEmptyValues) > 0 {
		shouldSkipEmptyValues = skipEmptyValues[0]
	} else {
		// Default to true, UNLESS it's a string/slice
		shouldSkipEmptyValues = true
		rv := reflect.TypeOf((*Val)(nil)).Elem()
		if rv.Kind() == reflect.String || rv.Kind() == reflect.Slice {
			shouldSkipEmptyValues = false
		}
	}

	return func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
		isEmpty := len(state) == 0
		if !isEmpty {
			allEmpty := true
			for _, s := range state {
				if s != "" {
					allEmpty = false
					break
				}
			}
			isEmpty = allEmpty
		}

		var typedInput Val
		var err error

		// User has opted to skip this callback if provided value is empty
		if isEmpty && shouldSkipEmptyValues {
			return state, nil
		}

		// Convert internal []string -> User's Typed Val
		if !isEmpty {
			typedInput, err = ctxForm.ParseState[Val](ctx, state)
			if err != nil {
				return nil, fmt.Errorf("failed to parse state: %w", err)
			}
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

func DefaultValueFnTypeConverter[T core.Model, Val types.Value](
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
