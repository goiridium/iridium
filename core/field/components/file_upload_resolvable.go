package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
)

type FileUploadResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	MultipleBool         util.Resolvable[*context.FieldContext[T], bool]
	AllowedMimeTypesArr  util.Resolvable[*context.FieldContext[T], []string]
	BlockedExtensionsArr util.Resolvable[*context.FieldContext[T], []string]
	AllowedExtensionsArr util.Resolvable[*context.FieldContext[T], []string]
	CaptureBool          util.Resolvable[*context.FieldContext[T], bool]
	MaxFileSizeBytesInt  util.Resolvable[*context.FieldContext[T], int64]
	MaxFilesCountInt     util.Resolvable[*context.FieldContext[T], int]
	MinFilesCountInt     util.Resolvable[*context.FieldContext[T], int]
	MaxFilenameLengthInt util.Resolvable[*context.FieldContext[T], int]
	DraggableBool        util.Resolvable[*context.FieldContext[T], bool]
	DeletableBool        util.Resolvable[*context.FieldContext[T], bool]
	StoreHandler         files.FileUploadStoreHandler[T]
	FileFindHandler      files.FileFindFilesHandler[T]
	FileDeleteHandler    files.FileDeleteFilesHandler[T]
}

func NewFileUploadResolvable[T core.Model](name string) *FileUploadResolvable[T] {
	return &FileUploadResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
	}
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
	util.SetFieldValue(&i.AllowedMimeTypesArr, accept)
	return i
}

// AcceptFn is a callback to determine the state of Accept
func (i *FileUploadResolvable[T]) AcceptFn(accept func(ctx *context.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedMimeTypesArr, accept)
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

// MaxSizeBytes determines the maximum size of the file in bytes. Rule applies to all files if Multiple is enabled.
func (i *FileUploadResolvable[T]) MaxSizeBytes(size int64) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileSizeBytesInt, size)
	return i
}

// MaxSizeBytesFn is a callback to determine the state of MaxSizeBytes
func (i *FileUploadResolvable[T]) MaxSizeBytesFn(size func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileSizeBytesInt, size)
	return i
}

// MaxFiles determines the maximum number of files that can be uploaded.
func (i *FileUploadResolvable[T]) MaxFiles(files int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilesCountInt, files)
	return i
}

// MaxFilesFn is a callback to determine the state of MaxFiles
func (i *FileUploadResolvable[T]) MaxFilesFn(files func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilesCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MinFiles(files int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MinFilesCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MinFilesFn(files func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MinFilesCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MaxFilenameLength(length int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilenameLengthInt, length)
	return i
}

func (i *FileUploadResolvable[T]) MaxFilenameLengthFn(length func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilenameLengthInt, length)
	return i
}

func (i *FileUploadResolvable[T]) Deletable() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DeletableBool, true)
	return i
}

func (i *FileUploadResolvable[T]) DeletableFn(fn func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DeletableBool, fn)
	return i
}

func (i *FileUploadResolvable[T]) BlockedExtensions(extensions []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.BlockedExtensionsArr, extensions)
	return i
}

func (i *FileUploadResolvable[T]) BlockedExtensionsFn(extensions func(ctx *context.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.BlockedExtensionsArr, extensions)
	return i
}

func (i *FileUploadResolvable[T]) AllowedExtensions(extensions []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedExtensionsArr, extensions)
	return i
}
func (i *FileUploadResolvable[T]) AllowedExtensionsFn(extensions func(ctx *context.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedExtensionsArr, extensions)
	return i
}

//// Async determines if the file upload should be done asynchronously. Meaning it will upload immediately after being selected instead of with the form submission.
//func (i *FileUploadResolvable[T]) Async() *FileUploadResolvable[T] {
//	util.SetFieldValue(&i.AsyncBool, true)
//	return i
//}
//
//// AsyncFn is a callback to determine the state of Async
//func (i *FileUploadResolvable[T]) AsyncFn(async func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
//	util.SetFieldValue(&i.AsyncBool, async)
//	return i
//}

// StoreUsing is a callback that passes using a []*multipart.FileHeader where users can then save their files themselves.
func (i *FileUploadResolvable[T]) StoreUsing(store files.FileUploadStoreHandler[T]) *FileUploadResolvable[T] {
	i.StoreHandler = store
	return i
}

// FindFilesUsing is a callback that allows users to define where to find their files
func (i *FileUploadResolvable[T]) FindFilesUsing(handler files.FileFindFilesHandler[T]) *FileUploadResolvable[T] {
	i.FileFindHandler = handler
	return i
}

// DeleteFilesUsing is a callback that allows users to define how their files are deleted
func (i *FileUploadResolvable[T]) DeleteFilesUsing(handler files.FileDeleteFilesHandler[T]) *FileUploadResolvable[T] {
	i.FileDeleteHandler = handler
	return i
}

func (i *FileUploadResolvable[T]) GetUploadHandler() files.FileUploadStoreHandler[T] {
	return i.StoreHandler
}

func (i *FileUploadResolvable[T]) GetFindFilesHandler() files.FileFindFilesHandler[T] {
	return i.FileFindHandler
}

func (i *FileUploadResolvable[T]) GetDeleteFilesHandler() files.FileDeleteFilesHandler[T] {
	return i.FileDeleteHandler
}

//func (i FileUploadResolvable[T])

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
		AllowedMimeTypesArr:     i.AllowedMimeTypesArr,
		DeletableBool:           i.DeletableBool,
		BlockedExtensionsArr:    i.BlockedExtensionsArr,
		AllowedExtensionsArr:    i.AllowedExtensionsArr,
		MinFilesCountInt:        i.MinFilesCountInt,
		MaxFilenameLengthInt:    i.MaxFilenameLengthInt,
		CaptureBool:             i.CaptureBool,
		MaxFileSizeBytesInt:     i.MaxFileSizeBytesInt,
		MaxFilesCountInt:        i.MaxFilesCountInt,
		DraggableBool:           i.DraggableBool,
		StoreHandler:            i.StoreHandler,
		FileFindHandler:         i.FileFindHandler,
		FileDeleteHandler:       i.FileDeleteHandler,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *FileUploadResolvable[T]) Live() *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *FileUploadResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// Debounce will apply a debounce rate to your field to prevent excessive server requests.
func (r *FileUploadResolvable[T]) Debounce(debounce uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceFn is a callback wrapper for Debounce
func (r *FileUploadResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *FileUploadResolvable[T]) Required() *FileUploadResolvable[T] {
	r.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	r.ValidationRulesFn = append(r.ValidationRulesFn, rules.Required[T]())
	return r
}

// Rules allows you to provide a list of validation rules to run on your field.
func (r *FileUploadResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *FileUploadResolvable[T] {
	r.ValidationRulesFn = fns
	return r
}

// Label allows you to set a custom label for your field.
func (r *FileUploadResolvable[T]) Label(label string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *FileUploadResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *FileUploadResolvable[T]) DefaultValue(value string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *FileUploadResolvable[T]) DefaultValueFn(value func(ctx *context.FieldContext[T]) string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, func(ctx *context.FieldContext[T]) []string {
		return []string{value(ctx)}
	})
	return r
}

// DefaultArrValue allows you to set a default value for your field. This is for multi-value fields like checkboxes and selects.
func (r *FileUploadResolvable[T]) DefaultArrValue(value []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

// DefaultArrValueFn is a callback wrapper for DefaultArrValue
func (r *FileUploadResolvable[T]) DefaultArrValueFn(value func(ctx *context.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *FileUploadResolvable[T]) Disabled() *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *FileUploadResolvable[T]) DisabledFn(value func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *FileUploadResolvable[T]) ReadOnly() *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *FileUploadResolvable[T]) ReadOnlyFn(value func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *FileUploadResolvable[T]) ColumnSpanFixed(spans int) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *FileUploadResolvable[T]) ColumnSpanFixedFn(spans func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *context.FieldContext[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *FileUploadResolvable[T]) ColumnSpan(spans map[string]int) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *FileUploadResolvable[T]) ColumnSpanFn(spans func(ctx *context.FieldContext[T]) map[string]int) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *FileUploadResolvable[T]) ColumnSpanFull() *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *FileUploadResolvable[T]) Attributes(attributes templ.Attributes) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *FileUploadResolvable[T]) AttributesFn(attributes func(ctx *context.FieldContext[T]) templ.Attributes) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeFill is a callback that allows you to change your fields value before it is filled from the current request.
func (r *FileUploadResolvable[T]) MutateStateBeforeFill(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	r.MutateStateBeforeFillFn = fn
	return r
}

// MutateStateBeforeValidate is a callback that allows you to change your fields value before it is validated.
func (r *FileUploadResolvable[T]) MutateStateBeforeValidate(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	r.MutateStateBeforeValidateFn = fn
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *FileUploadResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *FileUploadResolvable[T]) Inline() *FileUploadResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *FileUploadResolvable[T]) InlineFn(value func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// END GENERATED METHODS
