package field

import (
	"fmt"
	"reflect"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/tools"
)

// AdaptRuleCtx adapts a typed field callback into the generic ICtxRule callback
// that the rules package's dynamic constructors (Conditional, Dynamic, ...)
// consume. This is what lets those constructors stay non-generic while the
// field builders still expose a fully-typed func(*ctxform.Field[T]) to users.
//
// An error the callback returns fails the request (see callbackerr), named
// for setter, the builder method it was given to ("RequiredFn"). The rule
// gets R's zero value, so a Conditional rule doesn't run; the request answers
// with the error before anything is saved.
//
// The cast is safe by construction: during validation the engine always passes
// the field's own *ctxform.Field[T], through its Rule(), as the ICtxRule (see
// RunFieldValidation and CustomRule[M].Validate, which unwraps it the same way).
func AdaptRuleCtx[T core.Model, R any](setter string, fn func(ctx *ctxform.Field[T]) (R, error)) func(ctxrules.ICtxRule) R {
	return func(ctx ctxrules.ICtxRule) R {
		fieldCtx := fieldOfRule[T](ctx)
		var zero R
		if tools.CallbackSkipped(fieldCtx) {
			return zero
		}
		value, err := fn(fieldCtx)
		if err != nil {
			_ = tools.CallbackFailed(fieldCtx, setter, err)
			return zero
		}
		return value
	}
}

// AdaptRuleArgs2 / AdaptRuleArgs3 are the variants of AdaptRuleCtx for the
// dynamic rules whose callback returns its argument(s), whether the rule
// runs, and an error: InFn's (allowed []string, run bool, err error),
// LengthBetweenFn's (min, max int, run bool, err error). The rules package
// gets the arguments and the run flag; after an error the rule doesn't run,
// and the request fails as with AdaptRuleCtx.
func AdaptRuleArgs2[T core.Model, A any](setter string, fn func(ctx *ctxform.Field[T]) (A, bool, error)) func(ctxrules.ICtxRule) (A, bool) {
	return func(ctx ctxrules.ICtxRule) (A, bool) {
		fieldCtx := fieldOfRule[T](ctx)
		var zero A
		if tools.CallbackSkipped(fieldCtx) {
			return zero, false
		}
		value, run, err := fn(fieldCtx)
		if err != nil {
			_ = tools.CallbackFailed(fieldCtx, setter, err)
			return zero, false
		}
		return value, run
	}
}

func AdaptRuleArgs3[T core.Model, A, B any](setter string, fn func(ctx *ctxform.Field[T]) (A, B, bool, error)) func(ctxrules.ICtxRule) (A, B, bool) {
	return func(ctx ctxrules.ICtxRule) (A, B, bool) {
		fieldCtx := fieldOfRule[T](ctx)
		var zeroA A
		var zeroB B
		if tools.CallbackSkipped(fieldCtx) {
			return zeroA, zeroB, false
		}
		a, b, run, err := fn(fieldCtx)
		if err != nil {
			_ = tools.CallbackFailed(fieldCtx, setter, err)
			return zeroA, zeroB, false
		}
		return a, b, run
	}
}

// fieldOfRule returns the field context a rule's context was made from,
// which is one of a form over T; anything else is a mistake in Iridium.
func fieldOfRule[T core.Model](ctx ctxrules.ICtxRule) *ctxform.Field[T] {
	field, ok := ctxform.FieldFrom[T](ctx)
	if !ok {
		got := any(ctx)
		if rule, isRule := ctx.(*ctxform.RuleContext); isRule && rule != nil {
			got = rule.Field()
		}
		panic(fmt.Sprintf("field: a rule for a form over %s ran with a %T context", reflect.TypeFor[T](), got))
	}
	return field
}
