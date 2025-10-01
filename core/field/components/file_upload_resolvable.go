package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/traits"
)

type FileUploadResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
}

func NewFileUploadResolvable[T any](name string) *FileUploadResolvable[T] {
	return &FileUploadResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Form hooks
func (i *FileUploadResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	i.AfterStateHydratedFn = fn
	return i

}

func (i *FileUploadResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *FileUploadResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *FileUploadResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

func (rg *FileUploadResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Other
func (fup *FileUploadResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*FileUploadResolvable[T], *FileUploadConcrete, *context.FieldContext[T]](
		ctx, resolvers.FileUploadResolver, fup,
	)
}

func (i *FileUploadResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &FileUploadResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
	}
}
