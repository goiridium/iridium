package nested

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterFileUploadConfigResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*FileUploadConfigResolvable[T], *FileUploadConfigConcrete, *ctxForm.Field[T]](
		resolvers.FileUploadConfigResolver, func(ctx *ctxForm.Field[T], v *FileUploadConfigResolvable[T]) (*FileUploadConfigConcrete, error) {
			multiple := v.MultipleBool.Get(ctx)
			maxStorageFileCount := v.MaxStorageFileCountInt.Get(ctx)
			warnIfMultipleUploadAllowsOneFile(multiple, maxStorageFileCount)

			return &FileUploadConfigConcrete{
				MultipleBool:              multiple,
				MaxFilenameLengthInt:      v.MaxFilenameLengthInt.Get(ctx),
				MaxFileSizeBytesInt:       v.MaxFileSizeBytesInt.Get(ctx),
				MaxStorageFileCountInt:    maxStorageFileCount,
				MaxTempFileCountInt:       v.MaxTempFileCountInt.Get(ctx),
				MaxStorageDirSizeBytesInt: v.MaxStorageDirSizeBytesInt.Get(ctx),
				MaxTempDirBytesInt:        v.MaxTempDirBytesInt.Get(ctx),
				AllowedMIMETypesArr:       v.AllowedMIMETypesArr.Get(ctx),
				BlockedExtensionsArr:      v.BlockedExtensionsArr.Get(ctx),
				AllowedExtensionsArr:      v.AllowedExtensionsArr.Get(ctx),
			}, nil
		},
	)

}

func warnIfMultipleUploadAllowsOneFile(multiple bool, maxStorageFileCount int) {
	if multiple && maxStorageFileCount == 1 {
		logger.Warn(
			"file upload enables multiple selection but allows only %d stored file; configure StorageMaxFileCount with a value greater than one",
			maxStorageFileCount,
		)
	}
}
