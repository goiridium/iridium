package util

import "iridium/core/context"

type Resolvable[V any] struct {
	StaticValue V
	Resolver    func(fieldContext *context.FieldContext) V
	IsStatic    bool
}

func SetFieldValue[V any](field *Resolvable[V], value any) {
	switch v := value.(type) {
	case V:
		*field = Resolvable[V]{StaticValue: v, IsStatic: true}
	case func(fieldContext *context.FieldContext) V:
		*field = Resolvable[V]{Resolver: v, IsStatic: false}
	}
}

func (r *Resolvable[V]) GetStatic() V {
	return r.StaticValue
}

func (r *Resolvable[V]) Get(ctx *context.FieldContext) V {
	if r.IsStatic {
		return r.StaticValue
	}
	return r.Resolver(ctx)
}
