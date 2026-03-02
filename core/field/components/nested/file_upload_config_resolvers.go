package nested

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func RegisterFileUploadConfigResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*FileUploadConfigResolvable[T], *FileUploadConfigConcrete, *ctxForm.Field[T]](
		resolvers.FileUploadConfigResolver, func(ctx *ctxForm.Field[T], v *FileUploadConfigResolvable[T]) (*FileUploadConfigConcrete, error) {
			return &FileUploadConfigConcrete{
				MultipleBool:              v.MultipleBool.Get(ctx),
				MaxFilenameLengthInt:      v.MaxFilenameLengthInt.Get(ctx),
				MaxFileSizeBytesInt:       v.MaxFileSizeBytesInt.Get(ctx),
				MaxStorageFileCountInt:    v.MaxStorageFileCountInt.Get(ctx),
				MaxTempFileCountInt:       v.MaxTempFileCountInt.Get(ctx),
				MaxStorageDirSizeBytesInt: v.MaxStorageDirSizeBytesInt.Get(ctx),
				MaxTempDirBytesInt:        v.MaxTempDirBytesInt.Get(ctx),
				AllowedMimeTypesArr:       v.AllowedMimeTypesArr.Get(ctx),
				BlockedExtensionsArr:      v.BlockedExtensionsArr.Get(ctx),
				AllowedExtensionsArr:      v.AllowedExtensionsArr.Get(ctx),
			}, nil
		},
	)

}
