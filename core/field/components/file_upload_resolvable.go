package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/rules"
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

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

func (r *FileUploadResolvable[T]) Live() *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

func (r *FileUploadResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

func (r *FileUploadResolvable[T]) Debounce(debounce string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceStr, debounce)
	return r
}

func (r *FileUploadResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceStr, debounce)
	return r
}

func (r *FileUploadResolvable[T]) Required() *FileUploadResolvable[T] {
	r.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	r.ValidationRulesFn = append(r.ValidationRulesFn, rules.Required[T]())
	return r
}

func (r *FileUploadResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *FileUploadResolvable[T] {
	r.ValidationRulesFn = fns
	return r
}

func (r *FileUploadResolvable[T]) Label(label string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

func (r *FileUploadResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

func (r *FileUploadResolvable[T]) DefaultValue(value string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

func (r *FileUploadResolvable[T]) DefaultValueFn(value func(ctx *context.FieldContext[T]) string) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

func (r *FileUploadResolvable[T]) Disabled() *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

func (r *FileUploadResolvable[T]) DisabledFn(value func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

func (r *FileUploadResolvable[T]) ColumnSpanFixed(spans int) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

func (i *FileUploadResolvable[T]) ColumnSpanFixedFn(spans func(ctx *context.FieldContext[T]) int) *FileUploadResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *context.FieldContext[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

func (r *FileUploadResolvable[T]) ColumnSpan(spans map[string]int) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

func (r *FileUploadResolvable[T]) ColumnSpanFn(spans func(ctx *context.FieldContext[T]) map[string]int) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

func (r *FileUploadResolvable[T]) ColumnSpanFull() *FileUploadResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

func (r *FileUploadResolvable[T]) Attributes(attributes map[string]any) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

func (r *FileUploadResolvable[T]) AttributesFn(attributes func(ctx *context.FieldContext[T]) map[string]any) *FileUploadResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

func (r *FileUploadResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	r.AfterStateHydratedFn = fn
	return r
}

func (r *FileUploadResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateHydratedFn
}

func (r *FileUploadResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *FileUploadResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

func (r *FileUploadResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

func (ir *FileUploadResolvable[T]) Inline() *FileUploadResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

func (ir *FileUploadResolvable[T]) InlineFn(value func(ctx *context.FieldContext[T]) bool) *FileUploadResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

func (ir *FileUploadResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// END GENERATED METHODS
