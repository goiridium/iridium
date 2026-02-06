package nested

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/util"
)

const (
	MaxFilenameLength uint   = 250
	MaxFileSizeBytes  uint64 = 1024 * 1024 * 10
	MaxFileCount      uint   = 1
	MinFileCount      uint   = 0
)

type FileUploadConfigResolvable[T core.Model] struct {
	MultipleBool              util.Resolvable[*ctxPage.Field[T], bool]
	MaxFilenameLengthInt      util.Resolvable[*ctxPage.Field[T], uint]
	MaxFileSizeBytesInt       util.Resolvable[*ctxPage.Field[T], uint64]
	MaxStorageFileCountInt    util.Resolvable[*ctxPage.Field[T], uint]
	MaxTempFileCountInt       util.Resolvable[*ctxPage.Field[T], uint]
	MaxStorageDirSizeBytesInt util.Resolvable[*ctxPage.Field[T], uint64]
	MaxTempDirBytesInt        util.Resolvable[*ctxPage.Field[T], uint64]
	AllowedMimeTypesArr       util.Resolvable[*ctxPage.Field[T], []string]
	BlockedExtensionsArr      util.Resolvable[*ctxPage.Field[T], []string]
	AllowedExtensionsArr      util.Resolvable[*ctxPage.Field[T], []string]
}

func NewFileUploadConfigResolvable[T core.Model]() *FileUploadConfigResolvable[T] {
	return &FileUploadConfigResolvable[T]{
		MultipleBool:           util.Resolvable[*ctxPage.Field[T], bool]{StaticValue: false, IsStatic: true},
		MaxFilenameLengthInt:   util.Resolvable[*ctxPage.Field[T], uint]{StaticValue: MaxFilenameLength, IsStatic: true},
		MaxFileSizeBytesInt:    util.Resolvable[*ctxPage.Field[T], uint64]{StaticValue: MaxFileSizeBytes, IsStatic: true},
		MaxStorageFileCountInt: util.Resolvable[*ctxPage.Field[T], uint]{StaticValue: MaxFileCount, IsStatic: true},
		AllowedMimeTypesArr:    util.Resolvable[*ctxPage.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		BlockedExtensionsArr:   util.Resolvable[*ctxPage.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		AllowedExtensionsArr:   util.Resolvable[*ctxPage.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
	}
}

func (i *FileUploadConfigResolvable[T]) Copy() *FileUploadConfigResolvable[T] {
	return &FileUploadConfigResolvable[T]{
		MultipleBool:           i.MultipleBool,
		MaxFilenameLengthInt:   i.MaxFilenameLengthInt,
		MaxFileSizeBytesInt:    i.MaxFileSizeBytesInt,
		MaxStorageFileCountInt: i.MaxStorageFileCountInt,
		AllowedMimeTypesArr:    i.AllowedMimeTypesArr,
		BlockedExtensionsArr:   i.BlockedExtensionsArr,
		AllowedExtensionsArr:   i.AllowedExtensionsArr,
	}
}

func (i *FileUploadConfigResolvable[T]) Resolve(ctx *ctxPage.Field[T]) *FileUploadConfigConcrete {
	return bootstrap.MustResolveConcreteWithContext[*FileUploadConfigResolvable[T], *FileUploadConfigConcrete, *ctxPage.Field[T]](
		ctx, resolvers.FileUploadConfigResolver, i,
	)
}
