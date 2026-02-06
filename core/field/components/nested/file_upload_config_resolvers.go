package nested

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

func RegisterFileUploadConfigResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*FileUploadConfigResolvable[T], *FileUploadConfigConcrete, *ctxPage.Field[T]](
		resolvers.FileUploadConfigResolver, func(ctx *ctxPage.Field[T], v *FileUploadConfigResolvable[T]) (*FileUploadConfigConcrete, error) {
			return &FileUploadConfigConcrete{
				MultipleBool:         v.MultipleBool.Get(ctx),
				MaxFilenameLengthInt: v.MaxFilenameLengthInt.Get(ctx),
				MaxFileSizeBytesInt:  v.MaxFileSizeBytesInt.Get(ctx),
				MaxFileCountInt:      v.MaxStorageFileCountInt.Get(ctx),
				MinFileCountInt:      v.MinFileCountInt.Get(ctx),
				AllowedMimeTypesArr:  v.AllowedMimeTypesArr.Get(ctx),
				BlockedExtensionsArr: v.BlockedExtensionsArr.Get(ctx),
				AllowedExtensionsArr: v.AllowedExtensionsArr.Get(ctx),
			}, nil
		},
	)

}
