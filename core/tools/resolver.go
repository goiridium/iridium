package tools

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
)

// Resolvable is a builder's setting: a value set once (Label) or a callback
// that computes it for each request (LabelFn).
type Resolvable[Context ctxbase.CustomContext, V any] struct {
	StaticValue V
	// Resolver computes the value for a request. An error it returns fails
	// the request (see callbackerr): Get answers V's zero value, which the
	// request never shows or acts on.
	Resolver func(Context) (V, error)
	IsStatic bool
	// setter names the builder method the callback was given to, such as
	// "LabelFn", for the error it returns.
	setter string
}

// SetFieldValue sets field to value: a V, set once, or a callback that
// computes it for each request, func(Context) (V, error). Iridium's own
// callbacks that cannot fail may be a func(Context) V.
func SetFieldValue[Context ctxbase.CustomContext, V any](field *Resolvable[Context, V], value any) {
	switch v := value.(type) {
	case V:
		*field = Resolvable[Context, V]{StaticValue: v, IsStatic: true}
	case func(Context) (V, error):
		if v == nil {
			*field = Resolvable[Context, V]{}
			return
		}
		*field = Resolvable[Context, V]{Resolver: v, setter: setterName()}
	case func(Context) V:
		if v == nil {
			*field = Resolvable[Context, V]{}
			return
		}
		*field = Resolvable[Context, V]{Resolver: func(ctx Context) (V, error) { return v(ctx), nil }}
	default:
		logger.Assert(
			"Invalid field value type for Resolvable. Expected type %T or func(%s) (%s, error), but got %T",
			*new(V),
			reflect.TypeFor[Context](),
			reflect.TypeFor[V](),
			value,
		)
	}
}

// SetFieldCallback sets field to fn, a callback the builder method setter was
// given, for a setter that passes its callback on (a form's IDFn to
// FEIDable.SetFEIDFn): an error fn returns is named for setter, not for the
// method that set field.
func SetFieldCallback[Context ctxbase.CustomContext, V any](field *Resolvable[Context, V], setter string, fn func(Context) (V, error)) {
	if fn == nil {
		*field = Resolvable[Context, V]{}
		return
	}
	*field = Resolvable[Context, V]{Resolver: fn, setter: setter}
}

// setterName returns the name of the builder method that called
// SetFieldValue, such as "LabelFn", or "" when it can't tell.
func setterName() string {
	var pcs [1]uintptr
	// Skip runtime.Callers, setterName and SetFieldValue.
	if runtime.Callers(3, pcs[:]) == 0 {
		return ""
	}
	frame, _ := runtime.CallersFrames(pcs[:]).Next()
	name := frame.Function
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	// A closure ("func1") is no setter.
	if strings.HasPrefix(name, "func") {
		return ""
	}
	return name
}

// CallbackError is err, which a callback given to setter returned, named for
// the log by the setter and, when ctx tells it, the field the callback
// belongs to: "Address.City.LabelFn: <err>".
func CallbackError(ctx any, setter string, err error) error {
	if setter == "" {
		setter = "callback"
	}
	if field, ok := ctx.(interface{ FieldPath() string }); ok {
		if path := field.FieldPath(); path != "" {
			setter = path + "." + setter
		}
	}
	return fmt.Errorf("%s: %w", setter, err)
}

// CallbackFailed fails ctx's request with err, which a callback given to
// setter returned (see callbackerr and CallbackError), and returns the error
// it failed with. Code that runs a callback itself, rather than through a
// Resolvable, calls it and goes on with the callback's zero value, or stops.
func CallbackFailed(ctx ctxbase.CustomContext, setter string, err error) error {
	err = CallbackError(ctx, setter, err)
	callbackerr.Fail(ctxbase.RequestContext(ctx), err)
	return err
}

// Call runs fn, a callback the builder method setter was given, for ctx, as
// a Resolvable's Get runs one, for code that keeps the callback itself: once
// a callback has failed the request fn isn't called, and an error fn returns
// fails the request (CallbackFailed). Either way it answers the zero value.
func Call[Context ctxbase.CustomContext, V any](ctx Context, setter string, fn func(Context) (V, error)) V {
	var zero V
	if CallbackSkipped(ctx) {
		return zero
	}
	value, err := fn(ctx)
	if err != nil {
		_ = CallbackFailed(ctx, setter, err)
		return zero
	}
	return value
}

// NotFn is fn answering the opposite, with fn's error: a VisibleFn's
// callback as a HiddenFn's. It is nil when fn is.
func NotFn[Context any](fn func(Context) (bool, error)) func(Context) (bool, error) {
	if fn == nil {
		return nil
	}
	return func(ctx Context) (bool, error) {
		value, err := fn(ctx)
		return !value, err
	}
}

// MapFn is fn with convert applied to what it answers, or fn's error: a
// ColumnSpanFixedFn's column count as a span. It is nil when fn is.
func MapFn[Context, A, B any](fn func(Context) (A, error), convert func(A) B) func(Context) (B, error) {
	if fn == nil {
		return nil
	}
	return func(ctx Context) (B, error) {
		value, err := fn(ctx)
		if err != nil {
			var zero B
			return zero, err
		}
		return convert(value), nil
	}
}

// NoConcrete reports whether concrete, what a Must resolution answered, is
// nothing: nil, or a nil pointer. The registry's Must functions answer that
// when the resolver fails, and log its error.
func NoConcrete(concrete any) bool {
	if concrete == nil {
		return true
	}
	value := reflect.ValueOf(concrete)
	return value.Kind() == reflect.Pointer && value.IsNil()
}

// ResolverFailed fails ctx's request for the component named what, whose
// resolver failed (NoConcrete), as a callback's error does (callbackerr):
// the code that resolved it goes on without it, and the request is answered
// with an error.
func ResolverFailed(ctx ctxbase.CustomContext, what string) {
	callbackerr.Fail(ctxbase.RequestContext(ctx), fmt.Errorf("%s: its resolver failed", what))
}

// CallbackSkipped reports whether a callback already failed ctx's request,
// so code that runs a callback itself can skip it: nothing it returns would
// be shown or acted on.
func CallbackSkipped(ctx ctxbase.CustomContext) bool {
	return callbackerr.Failed(ctxbase.RequestContext(ctx))
}

// IsSet reports whether a value or a callback was set.
func (r *Resolvable[Context, V]) IsSet() bool {
	return r.IsStatic || r.Resolver != nil
}

func (r *Resolvable[Context, V]) GetStatic() V {
	return r.StaticValue
}

func (r *Resolvable[Context, V]) Get(ctx Context) V {
	if r.IsStatic || r.Resolver == nil {
		// Static text is the application's own interface text: show it in
		// the request's locale when the app's text catalogue translates it.
		if s, ok := any(r.StaticValue).(string); ok {
			if translated, changed := i18n.AutoText(ctx, s); changed {
				return any(translated).(V)
			}
		}
		// So are the labels of static options (selects, radios).
		if options, ok := any(r.StaticValue).(collections.IOrderedMap[string, string]); ok && options != nil {
			if translated := translateOptions(ctx, options); translated != nil {
				return any(translated).(V)
			}
		}
		return r.StaticValue
	}
	var zero V
	// Once a callback has failed the request, nothing more is shown or
	// acted on: the callbacks after it don't run.
	if CallbackSkipped(ctx) {
		return zero
	}
	value, err := r.Resolver(ctx)
	if err != nil {
		_ = CallbackFailed(ctx, r.setter, err)
		return zero
	}
	return value
}

// translateOptions returns options with their labels in ctx's locale, or nil
// when no label has a translation.
func translateOptions(ctx any, options collections.IOrderedMap[string, string]) collections.IOrderedMap[string, string] {
	options = collections.OrEmpty(options)
	var translated collections.IOrderedMap[string, string]
	for index, item := range options.Items() {
		label, changed := i18n.AutoText(ctx, item.Value)
		if !changed && translated == nil {
			continue
		}
		if translated == nil {
			translated = collections.NewOrderedMap[string, string]()
			for _, earlier := range options.Items()[:index] {
				translated.Set(earlier.Key, earlier.Value)
			}
		}
		translated.Set(item.Key, label)
	}
	return translated
}
