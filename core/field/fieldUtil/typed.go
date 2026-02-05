package fieldUtil

import (
	"fmt"
	"reflect"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/types"
)

func FieldStateTypeConverter[T core.Model, Val types.Value](
	fn func(state Val, ctx *ctxPage.Field[T]) (Val, error),
	skipEmptyValues ...bool,
) func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
	shouldSkipEmptyValues := true
	var userRequestedASkip *bool
	if len(skipEmptyValues) > 0 {
		userRequestedASkip = &skipEmptyValues[0]
	}

	if userRequestedASkip != nil && *userRequestedASkip {
		shouldSkipEmptyValues = true
	} else {
		rv := reflect.TypeOf((*Val)(nil)).Elem()

		// If Val is a string or ANY slice, we never skip empty values.
		if rv.Kind() == reflect.String || rv.Kind() == reflect.Slice {
			shouldSkipEmptyValues = false
		}
	}

	return func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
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
			typedInput, err = types.Parse[Val](state)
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
		return types.ToStringArr(typedOutput), nil
	}
}

func DefaultValueFnTypeConverter[T core.Model, Val types.Value](
	fn func(ctx *ctxPage.Field[T]) Val,
) func(ctx *ctxPage.Field[T]) []string {
	return func(ctx *ctxPage.Field[T]) []string {
		return []string{types.ToString(fn(ctx))}
	}
}
