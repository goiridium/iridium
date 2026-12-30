package nested

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

const (
	MaxFilenameLength int   = 250
	MaxFileSizeBytes  int64 = 1024 * 1024 * 10
	MaxFileCount      int   = 0
	MinFileCount      int   = 0
)

type FileUploadConfigResolvable[T core.Model] struct {
	MultipleBool              tools.Resolvable[*ctxform.Field[T], bool]
	MaxFilenameLengthInt      tools.Resolvable[*ctxform.Field[T], int]
	MaxFileSizeBytesInt       tools.Resolvable[*ctxform.Field[T], int64]
	MaxStorageFileCountInt    tools.Resolvable[*ctxform.Field[T], int]
	MaxTempFileCountInt       tools.Resolvable[*ctxform.Field[T], int]
	MaxStorageDirSizeBytesInt tools.Resolvable[*ctxform.Field[T], int64]
	MaxTempDirBytesInt        tools.Resolvable[*ctxform.Field[T], int64]
	AllowedMIMETypesArr       tools.Resolvable[*ctxform.Field[T], []string]
	AcceptLabelsArr           tools.Resolvable[*ctxform.Field[T], []string]
	BlockedExtensionsArr      tools.Resolvable[*ctxform.Field[T], []string]
	AllowedExtensionsArr      tools.Resolvable[*ctxform.Field[T], []string]
}

func NewFileUploadConfigResolvable[T core.Model]() *FileUploadConfigResolvable[T] {
	return &FileUploadConfigResolvable[T]{
		MultipleBool:           tools.Resolvable[*ctxform.Field[T], bool]{StaticValue: false, IsStatic: true},
		MaxFilenameLengthInt:   tools.Resolvable[*ctxform.Field[T], int]{StaticValue: MaxFilenameLength, IsStatic: true},
		MaxFileSizeBytesInt:    tools.Resolvable[*ctxform.Field[T], int64]{StaticValue: MaxFileSizeBytes, IsStatic: true},
		MaxStorageFileCountInt: tools.Resolvable[*ctxform.Field[T], int]{StaticValue: MaxFileCount, IsStatic: true},
		MaxTempFileCountInt:    tools.Resolvable[*ctxform.Field[T], int]{StaticValue: MaxFileCount * 3, IsStatic: true},
		// The storage directory is shared by every record and field using the
		// same path, so a size limit there is an app-wide quota: off unless
		// the app sets one. The temporary limit applies to one draft's uploads.
		MaxStorageDirSizeBytesInt: tools.Resolvable[*ctxform.Field[T], int64]{StaticValue: 0, IsStatic: true},
		MaxTempDirBytesInt:        tools.Resolvable[*ctxform.Field[T], int64]{StaticValue: 1024 * 1024 * 100, IsStatic: true},
		AllowedMIMETypesArr:       tools.Resolvable[*ctxform.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		AcceptLabelsArr:           tools.Resolvable[*ctxform.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		BlockedExtensionsArr:      tools.Resolvable[*ctxform.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		AllowedExtensionsArr:      tools.Resolvable[*ctxform.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
	}
}

func (i *FileUploadConfigResolvable[T]) Copy() *FileUploadConfigResolvable[T] {
	return &FileUploadConfigResolvable[T]{
		MultipleBool:              i.MultipleBool,
		MaxFilenameLengthInt:      i.MaxFilenameLengthInt,
		MaxFileSizeBytesInt:       i.MaxFileSizeBytesInt,
		MaxStorageFileCountInt:    i.MaxStorageFileCountInt,
		MaxTempFileCountInt:       i.MaxTempFileCountInt,
		MaxStorageDirSizeBytesInt: i.MaxStorageDirSizeBytesInt,
		MaxTempDirBytesInt:        i.MaxTempDirBytesInt,
		AllowedMIMETypesArr:       i.AllowedMIMETypesArr,
		AcceptLabelsArr:           i.AcceptLabelsArr,
		BlockedExtensionsArr:      i.BlockedExtensionsArr,
		AllowedExtensionsArr:      i.AllowedExtensionsArr,
	}
}

func (i *FileUploadConfigResolvable[T]) Resolve(ctx *ctxform.Field[T]) *FileUploadConfigConcrete {
	return registry.MustResolveConcreteWithContext[*FileUploadConfigResolvable[T], *FileUploadConfigConcrete, *ctxform.Field[T]](
		ctx, resolvers.FileUploadConfigResolver, i,
	)
}
