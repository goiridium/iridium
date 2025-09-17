package field

import (
	"errors"
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseFormFieldResolvable[T any] struct {
	BaseFieldResolvable[T]
	FormRouteFn func(r *http.Request) (string, error)
	LiveBool    util.Resolvable[*context.FieldContext[T], bool]
	DebounceStr util.Resolvable[*context.FieldContext[T], string]
}

func NewBaseFormFieldResolvable[T any](name string) *BaseFormFieldResolvable[T] {
	return &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: *NewBaseFieldResolvable[T](name),
		FormRouteFn: func(r *http.Request) (string, error) {
			return "", errors.New("form route callback not implemented")
		},
	}
}

func (bf *BaseFormFieldResolvable[T]) Resolve(ctx *context.FieldContext[T]) *BaseFormFieldConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *context.FieldContext[T]](
		ctx, resolvers.BaseFormFieldResolver, bf,
	)
}

func (bf *BaseFormFieldResolvable[T]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	bf.FormRouteFn = fn
}

func (bf *BaseFormFieldResolvable[T]) Copy() BaseFormFieldResolvable[T] {
	return BaseFormFieldResolvable[T]{
		BaseFieldResolvable: bf.BaseFieldResolvable.Copy(),
		FormRouteFn:         bf.FormRouteFn,
		LiveBool:            bf.LiveBool,
		DebounceStr:         bf.DebounceStr,
	}
}
