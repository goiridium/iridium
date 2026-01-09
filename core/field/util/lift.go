package util

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

func LiftFirstString[T core.Model](
	fn func(state string, ctx *ctxPage.Field[T]) (string, error),
) func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
	return func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
		in := ""
		if len(state) > 0 {
			in = state[0]
		}

		out, err := fn(in, ctx)
		return []string{out}, err
	}
}
