package tools

import (
	"reflect"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
)

type Resolvable[Context ctxbase.CustomContext, V any] struct {
	StaticValue V
	Resolver    func(Context) V
	IsStatic    bool
}

func SetFieldValue[Context ctxbase.CustomContext, V any](field *Resolvable[Context, V], value any) {
	switch v := value.(type) {
	case V:
		*field = Resolvable[Context, V]{StaticValue: v, IsStatic: true}
	case func(Context) V:
		*field = Resolvable[Context, V]{Resolver: v, IsStatic: false}
	default:
		logger.Assert(
			"Invalid field value type for Resolvable. Expected type %T or func(%s) %s, but got %T",
			*new(V),
			reflect.TypeFor[Context],
			reflect.TypeFor[V](),
			value,
		)
	}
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
	return r.Resolver(ctx)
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
