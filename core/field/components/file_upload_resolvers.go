package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/components/nested"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterFileUploadResolvers[T core.Model]() {
	nested.RegisterFileUploadConfigResolvers[T]()
	bootstrap.RegisterContextResolver[*FileUploadResolvable[T], *FileUploadConcrete, *context.FieldContext[T]](
		resolvers.FileUploadResolver,
		func(ctx *context.FieldContext[T], v *FileUploadResolvable[T]) (*FileUploadConcrete, error) {
			logger.Debug("max bytes", v.MaxFileSizeBytesInt.Get(ctx))
			return &FileUploadConcrete{
				BaseFormFieldConcrete:    v.BaseFormFieldResolvable.Resolve(ctx),
				FileUploadConfigConcrete: v.FileUploadConfigResolvable.Resolve(ctx),
				DraggableBool:            v.DraggableBool.Get(ctx),
				CaptureBool:              v.CaptureBool.Get(ctx),
			}, nil
		},
	)
}
