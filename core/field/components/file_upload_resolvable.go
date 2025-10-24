package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type FileUploadResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	MultipleBool  util.Resolvable[*context.FieldContext[T], bool]
	AcceptStr     util.Resolvable[*context.FieldContext[T], []string]
	CaptureBool   util.Resolvable[*context.FieldContext[T], bool]
	MaxSizeKBInt  util.Resolvable[*context.FieldContext[T], int]
	MaxFilesInt   util.Resolvable[*context.FieldContext[T], int]
	AsyncBool     util.Resolvable[*context.FieldContext[T], bool]
	DraggableBool util.Resolvable[*context.FieldContext[T], bool]
}

func NewFileUploadResolvable[T any](name string) *FileUploadResolvable[T] {
	return &FileUploadResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local Setters
func (i *FileUploadResolvable[T]) ColumnSpanFull() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, map[string]int{})
	return i
}

func (i *FileUploadResolvable[T]) ColumnSpanFixedFn(spans func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *context.FieldContext[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

func (i *FileUploadResolvable[T]) ColumnSpanFixed(span int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, map[string]int{"xs": span})
	return i
}

func (i *FileUploadResolvable[T]) Draggable() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DraggableBool, true)
	return i
}

func (i *FileUploadResolvable[T]) DraggableFn(fn func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DraggableBool, fn)
	return i
}

// Multiple determines if the file upload should allow multiple files to be uploaded.
func (i *FileUploadResolvable[T]) Multiple() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MultipleBool, true)
	return i
}

// MultipleFn is a callback to determine the state of Multiple
func (i *FileUploadResolvable[T]) MultipleFn(fn func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MultipleBool, fn)
	return i
}

// Accept determines the file types that can be uploaded.
func (i *FileUploadResolvable[T]) Accept(accept []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AcceptStr, accept)
	return i
}

// AcceptFn is a callback to determine the state of Accept
func (i *FileUploadResolvable[T]) AcceptFn(accept func(ctx *context.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AcceptStr, accept)
	return i
}

// NoCapture no capture will disable the `capture` api for this file upload.
// that attribute is generally used for mobile to allow users to open their camera.
func (i *FileUploadResolvable[T]) NoCapture() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.CaptureBool, true)
	return i
}

// CaptureFn is a callback to determine the state of NoCapture
func (i *FileUploadResolvable[T]) CaptureFn(capture func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.CaptureBool, capture)
	return i
}

// MaxSizeKB determines the maximum size of the file in KB. Rule applies to all files if Multiple is enabled.
func (i *FileUploadResolvable[T]) MaxSizeKB(size int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxSizeKBInt, size)
	return i
}

// MaxSizeKBFn is a callback to determine the state of MaxSizeKB
func (i *FileUploadResolvable[T]) MaxSizeKBFn(size func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxSizeKBInt, size)
	return i
}

// MaxFiles determines the maximum number of files that can be uploaded.
func (i *FileUploadResolvable[T]) MaxFiles(files int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilesInt, files)
	return i
}

// MaxFilesFn is a callback to determine the state of MaxFiles
func (i *FileUploadResolvable[T]) MaxFilesFn(files func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilesInt, files)
	return i
}

// Async determines if the file upload should be done asynchronously. Meaning it will upload immediately after being selected instead of with the form submission.
func (i *FileUploadResolvable[T]) Async() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AsyncBool, true)
	return i
}

// AsyncFn is a callback to determine the state of Async
func (i *FileUploadResolvable[T]) AsyncFn(async func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AsyncBool, async)
	return i
}

// Form hooks
func (i *FileUploadResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	i.AfterStateHydratedFn = fn
	return i

}

func (i *FileUploadResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *FileUploadResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *FileUploadResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

func (rg *FileUploadResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Other
func (fup *FileUploadResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*FileUploadResolvable[T], *FileUploadConcrete, *context.FieldContext[T]](
		ctx, resolvers.FileUploadResolver, fup,
	)
}

func (i *FileUploadResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &FileUploadResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		MultipleBool:            i.MultipleBool,
		AcceptStr:               i.AcceptStr,
		CaptureBool:             i.CaptureBool,
		MaxSizeKBInt:            i.MaxSizeKBInt,
		MaxFilesInt:             i.MaxFilesInt,
		AsyncBool:               i.AsyncBool,
		DraggableBool:           i.DraggableBool,
	}
}
