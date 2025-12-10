package components

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/nested"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
	files2 "github.com/iridiumgo/iridium/network/core/files"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FileUploadResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	*nested.FileUploadConfigResolvable[T]
	CaptureBool    util.Resolvable[*context.FieldContext[T], bool]
	DraggableBool  util.Resolvable[*context.FieldContext[T], bool]
	DeletableBool  util.Resolvable[*context.FieldContext[T], bool]
	FilePondDriver files2.FilePondDriver[T]
}

func NewFileUploadResolvable[T core.Model](name string) *FileUploadResolvable[T] {
	u := &FileUploadResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		FilePondDriver:          files2.NewLocalFileUploader[T]("./test_files/tmp", "./test_files/storage", false),
	}
	u.setUploadActions()
	return u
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

func (i *FileUploadResolvable[T]) Deletable() *FileUploadResolvable[T] {
	util.SetFieldValue(&i.DeletableBool, true)
	return i
}

func (i *FileUploadResolvable[T]) DeletableFn(fn func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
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
//func (i *FileUploadResolvable[T]) AsyncFn(async func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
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
func (i *FileUploadResolvable[T]) MaxSizeBytesFn(size func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileSizeBytesInt, size)
	return i
}

// MaxFiles determines the maximum number of files that can be uploaded.
func (i *FileUploadResolvable[T]) MaxFiles(files uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileCountInt, files)
	return i
}

// MaxFilesFn is a callback to determine the state of MaxFiles
func (i *FileUploadResolvable[T]) MaxFilesFn(files func(ctx *context.FieldContext[T]) uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFileCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MinFiles(files uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MinFileCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MinFilesFn(files func(ctx *context.FieldContext[T]) uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MinFileCountInt, files)
	return i
}

func (i *FileUploadResolvable[T]) MaxFilenameLength(length uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilenameLengthInt, length)
	return i
}

func (i *FileUploadResolvable[T]) MaxFilenameLengthFn(length func(ctx *context.FieldContext[T]) uint) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.MaxFilenameLengthInt, length)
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

func (i *FileUploadResolvable[T]) AllowedMimeTypes(mimeTypes []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedMimeTypesArr, mimeTypes)
	return i
}

func (i *FileUploadResolvable[T]) AllowedMimeTypesFn(mimeTypes func(ctx *context.FieldContext[T]) []string) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.AllowedMimeTypesArr, mimeTypes)
	return i
}

func (i *FileUploadResolvable[T]) GetFilePondDriver() files2.FilePondDriver[T] {
	return i.FilePondDriver
}

func (i *FileUploadResolvable[T]) setUploadActions() {
	i.Actionable.Register(i.NameStr, func(route string, mux wrapper.IMux) {
		mux.HandleFunc(route+"/filepond", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && r.URL.Query().Get("_method") == "DELETE" {
				r.Method = "DELETE"
			}

			// 1. Enforce Max Size (DoS Protection) if set
			// This is a rough check on the whole body, individual file checks happen later
			if i.MaxFileSizeBytesInt.IsStatic && i.MaxFileSizeBytesInt.StaticValue > 0 {
				r.Body = http.MaxBytesReader(w, r.Body, i.MaxFileSizeBytesInt.StaticValue*10) // Allow some overhead
			}

			err := r.ParseMultipartForm(32 << 20)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("File too large or invalid form"))
				return
			}

			// 2. Validate Files
			if err := i.validateFiles(r.MultipartForm.File); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
				return
			}

			err = i.FilePondDriver.HandleServerRequest("related_files", &context.FieldContext[T]{
				FormSubmitContext: context.FormSubmitContext[T]{
					Context: context.NewContext(r, w),
				},
			}, r.MultipartForm.File)
			if err != nil {
				fmt.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(err.Error()))
			}
		})
	})
}

func (i *FileUploadResolvable[T]) validateFiles(files map[string][]*multipart.FileHeader) error {
	for _, fileHeaders := range files {
		for _, fh := range fileHeaders {
			// Check path traversal
			if strings.Contains(fh.Filename, "..") || strings.Contains(fh.Filename, "/") || strings.Contains(fh.Filename, "\\") {
				return fmt.Errorf("invalid filename: path traversal detected")
			}

			// Check file size
			if i.MaxFileSizeBytesInt.IsStatic && i.MaxFileSizeBytesInt.StaticValue > 0 {
				if fh.Size > i.MaxFileSizeBytesInt.StaticValue {
					return fmt.Errorf("file too large: %d bytes (max: %d)", fh.Size, i.MaxFileSizeBytesInt.StaticValue)
				}
			}

			if fh.Size == 0 {
				return fmt.Errorf("file is empty")
			}

			// Check MIME type
			if i.AllowedMimeTypesArr.IsStatic && len(i.AllowedMimeTypesArr.StaticValue) > 0 {
				mimeType := fh.Header.Get("Content-Type")
				allowed := false
				for _, allowedType := range i.AllowedMimeTypesArr.StaticValue {
					if mimeType == allowedType || strings.HasPrefix(mimeType, allowedType) {
						allowed = true
						break
					}
				}
				if !allowed {
					return fmt.Errorf("file type not allowed: %s", mimeType)
				}
			}

			// Check extensions
			ext := strings.ToLower(filepath.Ext(fh.Filename))

			// Blocked extensions
			if i.BlockedExtensionsArr.IsStatic && len(i.BlockedExtensionsArr.StaticValue) > 0 {
				for _, blocked := range i.BlockedExtensionsArr.StaticValue {
					if ext == strings.ToLower(blocked) {
						return fmt.Errorf("file extension not allowed: %s", ext)
					}
				}
			}

			// Allowed extensions
			if i.AllowedExtensionsArr.IsStatic && len(i.AllowedExtensionsArr.StaticValue) > 0 {
				allowed := false
				for _, allowedExt := range i.AllowedExtensionsArr.StaticValue {
					if ext == strings.ToLower(allowedExt) {
						allowed = true
						break
					}
				}
				if !allowed {
					return fmt.Errorf("file extension not allowed: %s", ext)
				}
			}
		}
	}
	return nil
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
		FilePondDriver:          i.FilePondDriver,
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
