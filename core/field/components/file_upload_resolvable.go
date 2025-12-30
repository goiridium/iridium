package components

import (
	"errors"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/nested"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
)

type FileUploadResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	*nested.FileUploadConfigResolvable[T]
	// StoragePath is the storage path to save and read files from.
	// Please note: This is not the absolute path on disk, but the path used by your FilePondDriver implementation.
	// For example, if you are using the LocalFileUploader and set the base storage path to "./storage",
	// and set the StoragePath to "uploads", the files will be stored in "./storage/uploads".
	// The location of temporary files is not affected by this field.
	StoragePathStr        util.Resolvable[*ctxPage.FieldContext[T], string]
	FileValidationRules   []rules.FileValidationCallback[T]
	CaptureBool           util.Resolvable[*ctxPage.FieldContext[T], bool]
	DraggableBool         util.Resolvable[*ctxPage.FieldContext[T], bool]
	DeletableBool         util.Resolvable[*ctxPage.FieldContext[T], bool]
	FilePondDriver        files.FilePondDriver[T]
	FileValidationRulesFn []rules.FileValidationCallback[T]
	VisibilityFn          func(ctx *ctxPage.FieldContext[T], fileUid string) bool
}

func NewFileUploadResolvable[T core.Model](name string) *FileUploadResolvable[T] {
	u := &FileUploadResolvable[T]{
		BaseFormFieldResolvable:    field.NewBaseFormFieldResolvable[T](name),
		FileUploadConfigResolvable: nested.NewFileUploadConfigResolvable[T](),
		FilePondDriver:             files.NewLocalFileUploader[T]("./test_files/tmp", "./test_files/storage", false),
	}
	return u
}

func (i *FileUploadResolvable[T]) StoragePath(path string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.StoragePathStr, path)
	return i
}

func (i *FileUploadResolvable[T]) StoragePathFn(fn func(ctx *ctxPage.FieldContext[T]) string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.StoragePathStr, fn)
	return i
}

func (i *FileUploadResolvable[T]) Draggable() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DraggableBool, true)
	return i
}

func (i *FileUploadResolvable[T]) DraggableFn(fn func(ctx *ctxPage.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DraggableBool, fn)
	return i
}

// Multiple determines if the file upload should allow multiple files to be uploaded.
func (i *FileUploadResolvable[T]) Multiple() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MultipleBool, true)
	return i
}

// MultipleFn is a callback to determine the state of Multiple
func (i *FileUploadResolvable[T]) MultipleFn(fn func(ctx *ctxPage.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MultipleBool, fn)
	return i
}

// Accept determines the file types that can be uploaded.
func (i *FileUploadResolvable[T]) Accept(accept []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedMimeTypesArr, accept)
	return i
}

// AcceptFn is a callback to determine the state of Accept
func (i *FileUploadResolvable[T]) AcceptFn(accept func(ctx *ctxPage.FieldContext[T]) []string) *FileUploadResolvable[T] {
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
func (i *FileUploadResolvable[T]) CaptureFn(capture func(ctx *ctxPage.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.CaptureBool, capture)
	return i
}

func (i *FileUploadResolvable[T]) Deletable() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DeletableBool, true)
	return i
}

func (i *FileUploadResolvable[T]) DeletableFn(fn func(ctx *ctxPage.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DeletableBool, fn)
	return i
}

//// Async determines if the file upload should be done asynchronously. Meaning it will upload immediately after being selected instead of with the form submission.
//func (i *FileUploadResolvable[T]) Async() *FileUploadResolvable[T] {
//	util.SetFieldValue(&i.AsyncBool, true)
//	return i
//}
//
//// AsyncFn is a callback to determine the state of Async
//func (i *FileUploadResolvable[T]) AsyncFn(async func(ctx *page.FieldContext[T]) bool) *FileUploadResolvable[T] {
//	util.SetFieldValue(&i.AsyncBool, async)
//	return i
//}

// File Upload config setters

// MaxSizeBytes determines the maximum size of the file in bytes. Rule applies to all files if Multiple is enabled.
func (i *FileUploadResolvable[T]) MaxSizeBytes(size uint64) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileSizeBytesInt, size)
	return i
}

// MaxSizeBytesFn is a callback to determine the state of MaxSizeBytes
func (i *FileUploadResolvable[T]) MaxSizeBytesFn(size func(ctx *ctxPage.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileSizeBytesInt, size)
	return i
}

// MaxFiles determines the maximum number of files that can be uploaded.
func (i *FileUploadResolvable[T]) MaxFiles(files uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileCountInt, files)
	return i
}

// MaxFilesFn is a callback to determine the state of MaxFiles
func (i *FileUploadResolvable[T]) MaxFilesFn(files func(ctx *ctxPage.FieldContext[T]) uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MinFiles(files uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MinFileCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MinFilesFn(files func(ctx *ctxPage.FieldContext[T]) uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MinFileCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MaxFilenameLength(length uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilenameLengthInt, length)
	return i
}

func (i *FileUploadResolvable[T]) MaxFilenameLengthFn(length func(ctx *ctxPage.FieldContext[T]) uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilenameLengthInt, length)
	return i
}

func (i *FileUploadResolvable[T]) BlockedExtensions(extensions []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.BlockedExtensionsArr, extensions)
	return i
}

func (i *FileUploadResolvable[T]) BlockedExtensionsFn(extensions func(ctx *ctxPage.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.BlockedExtensionsArr, extensions)
	return i
}

func (i *FileUploadResolvable[T]) AllowedExtensions(extensions []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedExtensionsArr, extensions)
	return i
}
func (i *FileUploadResolvable[T]) AllowedExtensionsFn(extensions func(ctx *ctxPage.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedExtensionsArr, extensions)
	return i
}

func (i *FileUploadResolvable[T]) AllowedMimeTypes(mimeTypes []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedMimeTypesArr, mimeTypes)
	return i
}

func (i *FileUploadResolvable[T]) AllowedMimeTypesFn(mimeTypes func(ctx *ctxPage.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedMimeTypesArr, mimeTypes)
	return i
}

func (i *FileUploadResolvable[T]) GetFilePondDriver() files.FilePondDriver[T] {
	return i.FilePondDriver
}

// Visibility allows you to define a callback to determine if a user can view/download a file.
func (r *FileUploadResolvable[T]) Visibility(fn func(ctx *ctxPage.FieldContext[T], fileUid string) bool) *FileUploadResolvable[T] {
	r.VisibilityFn = fn
	return r
}

func (r *FileUploadResolvable[T]) Validate(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, error) {
	for _, rule := range r.FileValidationRules {
		rulePassed, validationMsg := rule(ctx, files)
		if !rulePassed {
			return false, errors.New(validationMsg)
		}
	}
	return true, nil
}

//func (i FileUploadResolvable[T])

// Other
func (fup *FileUploadResolvable[T]) Resolve(ctx *ctxPage.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*FileUploadResolvable[T], *FileUploadConcrete, *ctxPage.FieldContext[T]](
		ctx, resolvers.FileUploadResolver, fup,
	)
}

func (i *FileUploadResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &FileUploadResolvable[T]{
		BaseFormFieldResolvable:    i.BaseFormFieldResolvable.Copy(),
		FileUploadConfigResolvable: i.FileUploadConfigResolvable.Copy(),
		DeletableBool:              i.DeletableBool,
		CaptureBool:                i.CaptureBool,
		DraggableBool:              i.DraggableBool,
		FilePondDriver:             i.FilePondDriver,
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
func (r *FileUploadResolvable[T]) LiveFn(value func(ctx *ctxPage.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// Debounce will apply a debounce rate to your field to prevent excessive server requests.
func (r *FileUploadResolvable[T]) Debounce(debounce uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceFn is a callback wrapper for Debounce
func (r *FileUploadResolvable[T]) DebounceFn(debounce func(ctx *ctxPage.FieldContext[T]) uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *FileUploadResolvable[T]) Required() *FileUploadResolvable[T] {
	r.RequiredBool = util.Resolvable[*ctxPage.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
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
func (r *FileUploadResolvable[T]) LabelFn(label func(ctx *ctxPage.FieldContext[T]) string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *FileUploadResolvable[T]) DefaultValue(value string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *FileUploadResolvable[T]) DefaultValueFn(value func(ctx *ctxPage.FieldContext[T]) string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, func(ctx *ctxPage.FieldContext[T]) []string {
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
func (r *FileUploadResolvable[T]) DefaultArrValueFn(value func(ctx *ctxPage.FieldContext[T]) []string) *FileUploadResolvable[T] {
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
func (r *FileUploadResolvable[T]) DisabledFn(value func(ctx *ctxPage.FieldContext[T]) bool) *FileUploadResolvable[T] {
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
func (r *FileUploadResolvable[T]) ReadOnlyFn(value func(ctx *ctxPage.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *FileUploadResolvable[T]) ColumnSpanFixed(spans int) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *FileUploadResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxPage.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.FieldContext[T]) map[string]int {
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
func (r *FileUploadResolvable[T]) ColumnSpanFn(spans func(ctx *ctxPage.FieldContext[T]) map[string]int) *FileUploadResolvable[T] {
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
func (r *FileUploadResolvable[T]) AttributesFn(attributes func(ctx *ctxPage.FieldContext[T]) templ.Attributes) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeFill is a callback that allows you to change your fields value before it is filled from the current request.
func (r *FileUploadResolvable[T]) MutateStateBeforeFill(fn func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	r.MutateStateBeforeFillFn = fn
	return r
}

// MutateStateBeforeValidate is a callback that allows you to change your fields value before it is validated.
func (r *FileUploadResolvable[T]) MutateStateBeforeValidate(fn func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	r.MutateStateBeforeValidateFn = fn
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *FileUploadResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *FileUploadResolvable[T]) Inline() *FileUploadResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *FileUploadResolvable[T]) InlineFn(value func(ctx *ctxPage.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// END GENERATED METHODS
