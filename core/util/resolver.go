package util

type Resolvable[Context any, V any] struct {
	StaticValue V
	Resolver    func(*Context) V
	IsStatic    bool
}

func SetFieldValue[Context any, V any](field *Resolvable[Context, V], value any) {
	switch v := value.(type) {
	case V:
		*field = Resolvable[Context, V]{StaticValue: v, IsStatic: true}
	case func(*Context) V:
		*field = Resolvable[Context, V]{Resolver: v, IsStatic: false}
	}
}

func (r *Resolvable[Context, V]) GetStatic() V {
	return r.StaticValue
}

func (r *Resolvable[Context, V]) Get(ctx *Context) V {
	if r.IsStatic || ctx == nil || r.Resolver == nil {
		return r.StaticValue
	}
	return r.Resolver(ctx)
}

//type Resolvable[V any] struct {
//	StaticValue V
//	Resolver    func(fieldContext *context.FieldContext) V
//	IsStatic    bool
//}
//
//func SetFieldValue[V any](field *Resolvable[V], value any) {
//	fmt.Println(value)
//	switch v := value.(type) {
//	case V:
//		*field = Resolvable[V]{StaticValue: v, IsStatic: true}
//	case func(fieldContext *context.FieldContext) V:
//		*field = Resolvable[V]{Resolver: v, IsStatic: false}
//	}
//}
//
//func (r *Resolvable[V]) GetStatic() V {
//	return r.StaticValue
//}
//
//func (r *Resolvable[V]) Get(ctx *context.FieldContext) V {
//	if r.IsStatic || ctx == nil || r.Resolver == nil {
//		return r.StaticValue
//	}
//	return r.Resolver(ctx)
//}
