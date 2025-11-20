package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterFileUploadResolvers[T any]() {
	bootstrap.RegisterContextResolver[*FileUploadResolvable[T], *FileUploadConcrete, *context.FieldContext[T]](
		resolvers.FileUploadResolver,
		func(ctx *context.FieldContext[T], v *FileUploadResolvable[T]) (*FileUploadConcrete, error) {
			exisitingFiles, err := v.FileFindHandler(ctx)
			if err != nil {
				return nil, err
			}

			return &FileUploadConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
				MultipleBool:          v.MultipleBool.Get(ctx),
				MaxFilesInt:           v.MaxFilesInt.Get(ctx),
				MaxFileSizeBytesInt:   v.MaxFileSizeBytesInt.Get(ctx),
				DraggableBool:         v.DraggableBool.Get(ctx),
				AsyncBool:             v.AsyncBool.Get(ctx),
				CaptureBool:           v.CaptureBool.Get(ctx),
				AcceptStr:             v.AcceptStr.Get(ctx),
				InitialFiles:          exisitingFiles,
			}, nil
		},
	)
}
