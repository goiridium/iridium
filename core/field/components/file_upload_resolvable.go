package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
)

type FileUploadResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
}

func NewFileUploadResolvable[T any](name string) *FileUploadResolvable[T] {
	return &FileUploadResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Other
func (fup *FileUploadResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*FileUploadResolvable[T], *FileUploadConcrete, *context.FieldContext[T]](
		ctx, resolvers.FileUploadResolver, fup,
	)
}
