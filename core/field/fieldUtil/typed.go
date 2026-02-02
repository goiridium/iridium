package fieldUtil

import (
	"fmt"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/types"
)

func FieldStateTypeConverter[T core.Model, Val types.Value](
	fn func(state Val, ctx *ctxPage.Field[T]) (Val, error),
) func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
	return func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
		// 1. Convert internal []string -> User's Typed Val
		// We use the Parse method we just created.
		typedInput, err := types.Parse[Val](state)
		if err != nil {
			return nil, fmt.Errorf("failed to parse state: %w", err)
		}

		// 2. Call the user's typed function
		typedOutput, err := fn(typedInput, ctx)
		if err != nil {
			return nil, err
		}

		// 3. Convert User's Typed Val -> internal []string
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
