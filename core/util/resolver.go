package util

import (
	"fmt"
	"iridium/core/context"
)

type ResolvableOld[T any, V any] struct {
	StaticValue V
	Resolver    func(*T) V
	IsStatic    bool
}

func SetFieldValueOld[T any, V any](field *ResolvableOld[T, V], value any) {
	switch v := value.(type) {
	case V:
		*field = ResolvableOld[T, V]{StaticValue: v, IsStatic: true}
	case func(*T) V:
		*field = ResolvableOld[T, V]{Resolver: v, IsStatic: false}
	}
}

func (r *ResolvableOld[T, V]) GetStatic() V {
	return r.StaticValue
}

func (r *ResolvableOld[T, V]) Get(ctx *T) V {
	if r.IsStatic {
		return r.StaticValue
	}
	return r.Resolver(ctx)
}

type Resolvable[V any] struct {
	StaticValue V
	Resolver    func(fieldContext *context.FieldContext) V
	IsStatic    bool
}

func SetFieldValue[V any](field *Resolvable[V], value any) {
	fmt.Println(value)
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
	if r.IsStatic || ctx == nil || r.Resolver == nil {
		return r.StaticValue
	}
	return r.Resolver(ctx)
}
