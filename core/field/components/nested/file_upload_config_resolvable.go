package nested

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/util"
)

const (
	MaxFilenameLength int   = 250
	MaxFileSizeBytes  int64 = 1024 * 1024 * 10
	MaxFileCount      int   = 1
	MinFileCount      int   = 0
)

type FileUploadConfigResolvable[T core.Model] struct {
	MultipleBool              util.Resolvable[*ctxPage.Field[T], bool]
	MaxFilenameLengthInt      util.Resolvable[*ctxPage.Field[T], int]
	MaxFileSizeBytesInt       util.Resolvable[*ctxPage.Field[T], int64]
	MaxStorageFileCountInt    util.Resolvable[*ctxPage.Field[T], int]
	MaxTempFileCountInt       util.Resolvable[*ctxPage.Field[T], int]
	MaxStorageDirSizeBytesInt util.Resolvable[*ctxPage.Field[T], int64]
	MaxTempDirBytesInt        util.Resolvable[*ctxPage.Field[T], int64]
	AllowedMimeTypesArr       util.Resolvable[*ctxPage.Field[T], []string]
	BlockedExtensionsArr      util.Resolvable[*ctxPage.Field[T], []string]
	AllowedExtensionsArr      util.Resolvable[*ctxPage.Field[T], []string]
}

func NewFileUploadConfigResolvable[T core.Model]() *FileUploadConfigResolvable[T] {
	return &FileUploadConfigResolvable[T]{
		MultipleBool:              util.Resolvable[*ctxPage.Field[T], bool]{StaticValue: false, IsStatic: true},
		MaxFilenameLengthInt:      util.Resolvable[*ctxPage.Field[T], int]{StaticValue: MaxFilenameLength, IsStatic: true},
		MaxFileSizeBytesInt:       util.Resolvable[*ctxPage.Field[T], int64]{StaticValue: MaxFileSizeBytes, IsStatic: true},
		MaxStorageFileCountInt:    util.Resolvable[*ctxPage.Field[T], int]{StaticValue: MaxFileCount, IsStatic: true},
		MaxTempFileCountInt:       util.Resolvable[*ctxPage.Field[T], int]{StaticValue: MaxFileCount * 3, IsStatic: true},
		MaxStorageDirSizeBytesInt: util.Resolvable[*ctxPage.Field[T], int64]{StaticValue: 1024 * 1024 * 100, IsStatic: true},
		MaxTempDirBytesInt:        util.Resolvable[*ctxPage.Field[T], int64]{StaticValue: 1024 * 1024 * 100, IsStatic: true},
		AllowedMimeTypesArr:       util.Resolvable[*ctxPage.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		BlockedExtensionsArr:      util.Resolvable[*ctxPage.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		AllowedExtensionsArr:      util.Resolvable[*ctxPage.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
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
