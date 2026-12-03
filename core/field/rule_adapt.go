package field

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
)

// AdaptRuleCtx adapts a typed field callback into the generic ICtxRule callback
// that the rules package's dynamic constructors (InFn, NotInFn, Conditional,
// ...) consume. This is what lets those constructors stay non-generic while the
// field builders still expose a fully-typed func(*ctxform.Field[T]) to users.
//
// The cast is safe by construction: during validation the engine always passes
// the field's own *ctxform.Field[T] as the ICtxRule (see RunFieldValidation and
// CustomRule[M].Validate, which performs the same cast).
func AdaptRuleCtx[T core.Model, R any](fn func(ctx *ctxform.Field[T]) R) func(ctxrules.ICtxRule) R {
	return func(ctx ctxrules.ICtxRule) R {
		return fn(ctx.(*ctxform.Field[T]))
	}
}

// AdaptRuleArgs2 / AdaptRuleArgs3 are the multi-return variants of AdaptRuleCtx,
// used by the dynamic arg rule builders whose callback returns its argument(s)
// plus a trailing `run bool` (e.g. InFn -> (allowed []string, run bool),
// LengthBetweenFn -> (min, max int, run bool)). Same safe cast as AdaptRuleCtx.
func AdaptRuleArgs2[T core.Model, A, B any](fn func(ctx *ctxform.Field[T]) (A, B)) func(ctxrules.ICtxRule) (A, B) {
	return func(ctx ctxrules.ICtxRule) (A, B) {
		return fn(ctx.(*ctxform.Field[T]))
	}
}

func AdaptRuleArgs3[T core.Model, A, B, C any](fn func(ctx *ctxform.Field[T]) (A, B, C)) func(ctxrules.ICtxRule) (A, B, C) {
	return func(ctx ctxrules.ICtxRule) (A, B, C) {
		return fn(ctx.(*ctxform.Field[T]))
	}
}
