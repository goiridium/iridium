package tree

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
)

func RegisterLifeCycleResolvers[T any]() {
	bootstrap.RegisterContextResolver[FormLifecycleManager[T], *context.FieldContext[T], *context.FormSubmitContext[T]](
		resolvers.FormLifecycleResolverNormal,
		func(ctx *context.FormSubmitContext[T], v FormLifecycleManager[T]) (*context.FieldContext[T], error) {

		},
	)
}
