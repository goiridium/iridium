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
	MultipleBool         util.Resolvable[*ctxPage.FieldContext[T], bool]
	MaxFilenameLengthInt util.Resolvable[*ctxPage.FieldContext[T], uint]
	MaxFileSizeBytesInt  util.Resolvable[*ctxPage.FieldContext[T], uint64]
	MaxFileCountInt      util.Resolvable[*ctxPage.FieldContext[T], uint]
	MinFileCountInt      util.Resolvable[*ctxPage.FieldContext[T], uint]
	AllowedMimeTypesArr  util.Resolvable[*ctxPage.FieldContext[T], []string]
	BlockedExtensionsArr util.Resolvable[*ctxPage.FieldContext[T], []string]
	AllowedExtensionsArr util.Resolvable[*ctxPage.FieldContext[T], []string]
}

func NewFileUploadConfigResolvable[T core.Model]() *FileUploadConfigResolvable[T] {
	return &FileUploadConfigResolvable[T]{
		MultipleBool:         util.Resolvable[*ctxPage.FieldContext[T], bool]{StaticValue: false, IsStatic: true},
		MaxFilenameLengthInt: util.Resolvable[*ctxPage.FieldContext[T], uint]{StaticValue: MaxFilenameLength, IsStatic: true},
		MaxFileSizeBytesInt:  util.Resolvable[*ctxPage.FieldContext[T], uint64]{StaticValue: MaxFileSizeBytes, IsStatic: true},
		MaxFileCountInt:      util.Resolvable[*ctxPage.FieldContext[T], uint]{StaticValue: MaxFileCount, IsStatic: true},
		MinFileCountInt:      util.Resolvable[*ctxPage.FieldContext[T], uint]{StaticValue: MinFileCount, IsStatic: true},
		AllowedMimeTypesArr:  util.Resolvable[*ctxPage.FieldContext[T], []string]{StaticValue: []string{}, IsStatic: true},
		BlockedExtensionsArr: util.Resolvable[*ctxPage.FieldContext[T], []string]{StaticValue: []string{}, IsStatic: true},
		AllowedExtensionsArr: util.Resolvable[*ctxPage.FieldContext[T], []string]{StaticValue: []string{}, IsStatic: true},
	}
}

func (i *FileUploadConfigResolvable[T]) Copy() *FileUploadConfigResolvable[T] {
	return &FileUploadConfigResolvable[T]{
		MultipleBool:         i.MultipleBool,
		MaxFilenameLengthInt: i.MaxFilenameLengthInt,
		MaxFileSizeBytesInt:  i.MaxFileSizeBytesInt,
		MaxFileCountInt:      i.MaxFileCountInt,
		MinFileCountInt:      i.MinFileCountInt,
		AllowedMimeTypesArr:  i.AllowedMimeTypesArr,
		BlockedExtensionsArr: i.BlockedExtensionsArr,
		AllowedExtensionsArr: i.AllowedExtensionsArr,
	}
}

func (i *FileUploadConfigResolvable[T]) Resolve(ctx *ctxPage.FieldContext[T]) *FileUploadConfigConcrete {
	return bootstrap.MustResolveConcreteWithContext[*FileUploadConfigResolvable[T], *FileUploadConfigConcrete, *ctxPage.FieldContext[T]](
		ctx, resolvers.FileUploadConfigResolver, i,
	)
}
