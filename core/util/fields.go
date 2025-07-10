package util

type Resolvable[T any, V any] struct {
	StaticValue V
	Resolver    func(*T) V
	IsStatic    bool
}

func SetFieldValue[T any, V any](field *Resolvable[T, V], value any) {
	switch v := value.(type) {
	case V:
		*field = Resolvable[T, V]{StaticValue: v, IsStatic: true}
	case func(*T) V:
		*field = Resolvable[T, V]{Resolver: v, IsStatic: false}
	}
}

type StringOrFunc[T any] interface {
	string | func(*T) string
}

type BoolOrFunc[T any] interface {
	bool | func(*T) bool
}

func (r *Resolvable[T, V]) GetStatic() V {
	return r.StaticValue
}

func (r *Resolvable[T, V]) Get(ctx *T) V {
	if r.IsStatic {
		return r.StaticValue
	}
	return r.Resolver(ctx)
}
