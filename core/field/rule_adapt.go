package field

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
)

// AdaptRuleCtx adapts a typed field callback into the generic ICtxRule callback
// that the rules package's dynamic constructors (InFn, NotInFn, Conditional,
// ...) consume. This is what lets those constructors stay non-generic while the
// field builders still expose a fully-typed func(*ctxForm.Field[T]) to users.
//
// The cast is safe by construction: during validation the engine always passes
// the field's own *ctxForm.Field[T] as the ICtxRule (see RunFieldValidation and
// CustomRule[M].Validate, which performs the same cast).
func AdaptRuleCtx[T core.Model, R any](fn func(ctx *ctxForm.Field[T]) R) func(ctxRules.ICtxRule) R {
	return func(ctx ctxRules.ICtxRule) R {
		return fn(ctx.(*ctxForm.Field[T]))
	}
}

// AdaptRuleArgs2 / AdaptRuleArgs3 are the multi-return variants of AdaptRuleCtx,
// used by the dynamic arg rule builders whose callback returns its argument(s)
// plus a trailing `run bool` (e.g. InFn -> (allowed []string, run bool),
// LengthBetweenFn -> (min, max int, run bool)). Same safe cast as AdaptRuleCtx.
func AdaptRuleArgs2[T core.Model, A, B any](fn func(ctx *ctxForm.Field[T]) (A, B)) func(ctxRules.ICtxRule) (A, B) {
	return func(ctx ctxRules.ICtxRule) (A, B) {
		return fn(ctx.(*ctxForm.Field[T]))
	}
}

func AdaptRuleArgs3[T core.Model, A, B, C any](fn func(ctx *ctxForm.Field[T]) (A, B, C)) func(ctxRules.ICtxRule) (A, B, C) {
	return func(ctx ctxRules.ICtxRule) (A, B, C) {
		return fn(ctx.(*ctxForm.Field[T]))
	}
}
