package tools

import (
	"reflect"

	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/logger"
)

type Resolvable[Context ctxBase.CustomContext, V any] struct {
	StaticValue V
	Resolver    func(Context) V
	IsStatic    bool
}

func SetFieldValue[Context ctxBase.CustomContext, V any](field *Resolvable[Context, V], value any) {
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
		return r.StaticValue
	}
	return r.Resolver(ctx)
}
