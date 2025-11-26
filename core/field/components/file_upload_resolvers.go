package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterFileUploadResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*FileUploadResolvable[T], *FileUploadConcrete, *context.FieldContext[T]](
		resolvers.FileUploadResolver,
		func(ctx *context.FieldContext[T], v *FileUploadResolvable[T]) (*FileUploadConcrete, error) {
			exisitingFiles, err := v.FileFindHandler(ctx)
			if err != nil {
				return nil, err
			}
			logger.Debug("max bytes", v.MaxFileSizeBytesInt.Get(ctx))
			return &FileUploadConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
				FileUploadConfig: &files.FileUploadConfig{
					MultipleBool:         v.MultipleBool.Get(ctx),
					MaxFilenameLengthInt: v.MaxFilenameLengthInt.Get(ctx),
					MaxFileSizeBytesInt:  v.MaxFileSizeBytesInt.Get(ctx),
					AllowedMimeTypesArr:  v.AllowedMimeTypesArr.Get(ctx),
					BlockedExtensionsArr: v.BlockedExtensionsArr.Get(ctx),
					AllowedExtensionsArr: v.AllowedExtensionsArr.Get(ctx),
					MaxFileCountInt:      v.MaxFilesCountInt.Get(ctx),
					MinFileCountInt:      v.MinFilesCountInt.Get(ctx),
				},
				DraggableBool: v.DraggableBool.Get(ctx),
				CaptureBool:   v.CaptureBool.Get(ctx),
				InitialFiles:  exisitingFiles,
			}, nil
		},
	)
}
