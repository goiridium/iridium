package fields

import (
	"slices"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	fieldConfig "github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/field/fields/nested"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/types"
	"github.com/goiridium/iridium/internal/registry"
)

type FileUploadResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	*nested.FileUploadConfigResolvable[T]
	// Path is the storage path to save and read files from.
	// Please note: This is not the absolute path on disk, but the path used by your FilePondDriver implementation.
	// For example, if you are using the LocalFileUploader and set the base storage path to "./storage",
	// and set the Path to "uploads", the files will be stored in "./storage/uploads".
	// The location of temporary files is not affected by this field.
	PathStr        tools.Resolvable[*ctxform.Field[T], string]
	CaptureBool    tools.Resolvable[*ctxform.Field[T], bool]
	CaptureModeStr tools.Resolvable[*ctxform.Field[T], fieldConfig.FileUploadCapture]
	DraggableBool  tools.Resolvable[*ctxform.Field[T], bool]
	DeletableBool  tools.Resolvable[*ctxform.Field[T], bool]
	// MaxParallelUploadsInt is how many files the browser uploads at once.
	// Zero leaves FilePond's default (2).
	MaxParallelUploadsInt tools.Resolvable[*ctxform.Field[T], int]
	FilePondDriver        files.FilePondDriver
	VisibilityFn          func(ctx *ctxform.Field[T], fileUID string) bool
	RulesArr              []*rules.FileRule
	setTempMaxFileCount   bool
	setTempMaxDirSize     bool
}

// NewFileUpload builds an upload field. Without a driver it stores
// files with the local uploader on the configured storage paths, read when the
// field is used, so a field built before the app's config is set (a package
// variable, say) still uses its paths.
func NewFileUpload[T core.Model](name string, drivers ...files.FilePondDriver) *FileUploadResolvable[T] {
	registerFileUploadResolvers[T]()
	var driver files.FilePondDriver
	if len(drivers) > 0 {
		driver = drivers[0]
	}

	u := &FileUploadResolvable[T]{
		BaseFormFieldResolvable:    field.NewBaseFormFieldResolvable[T](name),
		FileUploadConfigResolvable: nested.NewFileUploadConfigResolvable[T](),
		DeletableBool:              tools.Resolvable[*ctxform.Field[T], bool]{StaticValue: true, IsStatic: true},
		FilePondDriver:             driver,
		RulesArr:                   []*rules.FileRule{},
		setTempMaxFileCount:        false,
		setTempMaxDirSize:          false,
	}
	return u
}

func (i *FileUploadResolvable[T]) Path(path string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.PathStr, path)
	return i
}

func (i *FileUploadResolvable[T]) PathFn(fn func(ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.PathStr, fn)
	return i
}

func (i *FileUploadResolvable[T]) Draggable(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.DraggableBool, len(on) == 0 || on[0])
	return i
}

func (i *FileUploadResolvable[T]) DraggableFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.DraggableBool, fn)
	return i
}

// MaxParallelUploads sets how many files the browser uploads at once when
// several are picked or dropped together. Below 1 leaves FilePond's default
// of 2.
func (i *FileUploadResolvable[T]) MaxParallelUploads(count int) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxParallelUploadsInt, count)
	return i
}

// MaxParallelUploadsFn is a callback to determine MaxParallelUploads.
func (i *FileUploadResolvable[T]) MaxParallelUploadsFn(fn func(ctx *ctxform.Field[T]) (int, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxParallelUploadsInt, fn)
	return i
}

// Multiple lets the field hold several files. Its value is then a list of
// file IDs: an As callback (AfterStateUpdatedAs, DefaultValueAs, or ctx.GetAs)
// that takes a []string sees every file.
func (i *FileUploadResolvable[T]) Multiple() *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MultipleBool, true)
	i.FieldNode().HoldsMany()
	return i
}

// MultipleFn is the per-request variant of Multiple: the field takes several
// files while fn returns true. An As callback that takes a []string sees
// every file either way.
func (i *FileUploadResolvable[T]) MultipleFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MultipleBool, fn)
	i.FieldNode().HoldsMany()
	return i
}

// Accept determines the file types that can be uploaded.
// The browser's file picker and the server both read the list: see
// rules.AllowedMIMETypes for how sniffed content matches it ("image/*",
// text formats such as text/csv).
func (i *FileUploadResolvable[T]) Accept(accept []string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.AllowedMIMETypesArr, accept)
	return i
}

// AcceptFn is a callback to determine the state of Accept
func (i *FileUploadResolvable[T]) AcceptFn(accept func(ctx *ctxform.Field[T]) ([]string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.AllowedMIMETypesArr, accept)
	return i
}

// AcceptLabels names the types Accept lists to the user, who reads them when
// they pick a file of another type: []string{"PDF", "Word"} gives "Expects PDF
// or Word". By default a type is named by the extension its files have
// (".pdf"), a wildcard in words ("images"), and a type Iridium doesn't know by
// its MIME type.
func (i *FileUploadResolvable[T]) AcceptLabels(labels []string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.AcceptLabelsArr, labels)
	return i
}

// AcceptLabelsFn is the per-request variant of AcceptLabels.
func (i *FileUploadResolvable[T]) AcceptLabelsFn(labels func(ctx *ctxform.Field[T]) ([]string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.AcceptLabelsArr, labels)
	return i
}

// Capture lets users take the file with their device's camera directly, on
// devices that support it (mostly phones); the browser picks the camera. Use
// CaptureMode to pick it.
func (i *FileUploadResolvable[T]) Capture(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.CaptureBool, len(on) == 0 || on[0])
	return i
}

// CaptureFn is the per-request variant of Capture.
func (i *FileUploadResolvable[T]) CaptureFn(capture func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.CaptureBool, capture)
	return i
}

// CaptureMode is Capture with the camera picked: the one facing the user
// (config.UserCapture) or the one facing away (config.EnvironmentCapture).
func (i *FileUploadResolvable[T]) CaptureMode(mode fieldConfig.FileUploadCapture) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.CaptureBool, true)
	tools.SetFieldValue(&i.CaptureModeStr, mode)
	return i
}

// CaptureModeFn is the per-request variant of CaptureMode; an empty mode
// leaves the camera to the browser.
func (i *FileUploadResolvable[T]) CaptureModeFn(fn func(ctx *ctxform.Field[T]) (fieldConfig.FileUploadCapture, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.CaptureBool, true)
	tools.SetFieldValue(&i.CaptureModeStr, fn)
	return i
}

// NoCapture disables the `capture` api for this file upload.
func (i *FileUploadResolvable[T]) NoCapture(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.CaptureBool, len(on) > 0 && !on[0])
	return i
}

// NoCaptureFn is the per-request variant of NoCapture.
func (i *FileUploadResolvable[T]) NoCaptureFn(capture func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.CaptureBool, tools.NotFn(capture))
	return i
}

// Deletable sets whether the user may remove the field's stored files; it is
// on by default, and Deletable(false) turns it off. Without it the uploader
// shows no remove or replace for them, and a save that drops one is refused;
// files uploaded since the form opened can still be taken back.
func (i *FileUploadResolvable[T]) Deletable(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.DeletableBool, len(on) == 0 || on[0])
	return i
}

// DeletableFn is the per-request variant of Deletable.
func (i *FileUploadResolvable[T]) DeletableFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.DeletableBool, fn)
	return i
}

//// Async determines if the file upload should be done asynchronously. Meaning it will upload immediately after being selected instead of with the form submission.
//func (i *FileUploadResolvable[T]) Async() *FileUploadResolvable[T] {
//	tools.SetFieldValue(&i.AsyncBool, true)
//	return i
//}
//
//// AsyncFn is a callback to determine the state of Async
//func (i *FileUploadResolvable[T]) AsyncFn(async func(ctx *page.Field[T]) bool) *FileUploadResolvable[T] {
//	tools.SetFieldValue(&i.AsyncBool, async)
//	return i
//}

// File Upload config setters

// MaxSizeBytes sets the largest size of each file, in bytes: 10 MB by default. 0 is no limit of the field's own.
// The config's MaxMultiPartFormSizeBytes holds the whole request, so whatever its own limit a field takes no file above
// that less room for the rest of the form: 1 MB, or an eighth of the request when that is less. The uploader names the
// smaller limit of the two, and in development the app says as it starts when size is the larger.
func (i *FileUploadResolvable[T]) MaxSizeBytes(size int64) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxFileSizeBytesInt, size)
	i.FieldNode().SetUploadLimit(size)
	return i
}

// MaxSizeBytesFn is the per-request variant of MaxSizeBytes.
func (i *FileUploadResolvable[T]) MaxSizeBytesFn(size func(ctx *ctxform.Field[T]) (int64, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxFileSizeBytesInt, size)
	i.FieldNode().SetUploadLimit(0)
	return i
}

// StorageMaxFileCount limits how many files the field holds: its stored files
// plus the draft's pending uploads, checked on every upload and on save. 0
// (the default) is no limit. Unless TempMaxFileCount is set, it also sets that
// to three times count.
func (i *FileUploadResolvable[T]) StorageMaxFileCount(count int) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxStorageFileCountInt, count)
	if !i.setTempMaxFileCount {
		tools.SetFieldValue(&i.MaxTempFileCountInt, count*3)
	}
	return i
}

// MaxFilesFn is a callback to determine the state of MaxFileCountStorage
func (i *FileUploadResolvable[T]) StorageMaxFileCountFn(files func(ctx *ctxform.Field[T]) (int, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxStorageFileCountInt, files)
	if !i.setTempMaxFileCount {
		tools.SetFieldValue(&i.MaxTempFileCountInt, tools.MapFn(files, func(count int) int { return count * 3 }))
	}
	return i
}

// TempMaxFileCount limits how many uploads one draft keeps waiting before the
// form is saved. 0 is no limit.
func (i *FileUploadResolvable[T]) TempMaxFileCount(count int) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxTempFileCountInt, count)
	i.setTempMaxFileCount = true
	return i
}

func (i *FileUploadResolvable[T]) TempMaxFileCountFn(count func(ctx *ctxform.Field[T]) (int, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxTempFileCountInt, count)
	i.setTempMaxFileCount = true
	return i
}

// StorageMaxDirSize limits the total size in bytes of the storage directory
// for the field's Path. Every record, field and form using that path shares
// the directory, so this is an app-wide quota: once it is reached, every
// upload to the path is refused. There is no limit by default. Unless
// TempMaxDirSize is set, it also sets that to twice max.
func (i *FileUploadResolvable[T]) StorageMaxDirSize(max int64) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxStorageDirSizeBytesInt, max)
	if !i.setTempMaxDirSize {
		tools.SetFieldValue(&i.MaxTempDirBytesInt, max*2)
	}
	return i
}

func (i *FileUploadResolvable[T]) StorageMaxDirSizeFn(fn func(ctx *ctxform.Field[T]) (int64, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxStorageDirSizeBytesInt, fn)
	if !i.setTempMaxDirSize {
		tools.SetFieldValue(&i.MaxTempDirBytesInt, tools.MapFn(fn, func(size int64) int64 { return size * 2 }))
	}
	return i
}

// TempMaxDirSize limits the total size in bytes of the uploads one draft keeps
// waiting before the form is saved (100 MB by default). 0 is no limit.
func (i *FileUploadResolvable[T]) TempMaxDirSize(max int64) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxTempDirBytesInt, max)
	i.setTempMaxDirSize = true
	return i
}

func (i *FileUploadResolvable[T]) TempMaxDirSizeFn(fn func(ctx *ctxform.Field[T]) (int64, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxTempDirBytesInt, fn)
	i.setTempMaxDirSize = true
	return i
}

func (i *FileUploadResolvable[T]) MaxFilenameLength(length int) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxFilenameLengthInt, length)
	return i
}

func (i *FileUploadResolvable[T]) MaxFilenameLengthFn(length func(ctx *ctxform.Field[T]) (int, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.MaxFilenameLengthInt, length)
	return i
}

func (i *FileUploadResolvable[T]) BlockedExtensions(extensions []string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.BlockedExtensionsArr, extensions)
	return i
}

func (i *FileUploadResolvable[T]) BlockedExtensionsFn(extensions func(ctx *ctxform.Field[T]) ([]string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.BlockedExtensionsArr, extensions)
	return i
}

func (i *FileUploadResolvable[T]) AllowedExtensions(extensions []string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.AllowedExtensionsArr, extensions)
	return i
}
func (i *FileUploadResolvable[T]) AllowedExtensionsFn(extensions func(ctx *ctxform.Field[T]) ([]string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.AllowedExtensionsArr, extensions)
	return i
}

func (i *FileUploadResolvable[T]) AllowedMIMETypes(mimeTypes []string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.AllowedMIMETypesArr, mimeTypes)
	return i
}

func (i *FileUploadResolvable[T]) AllowedMIMETypesFn(mimeTypes func(ctx *ctxform.Field[T]) ([]string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.AllowedMIMETypesArr, mimeTypes)
	return i
}

// FileRules appends file-specific validation rules (size, extension, mime type,
// count, etc.) to this upload. They run on every upload and a failing rule
// refuses it. A per-file rule (FileRule.PerFile: size, extension, mime type,
// name) sees only the new upload, and a save runs it again on each upload the
// saved value brings in. Any other rule (a count, a total size) sees the
// field's stored files plus the new one, and a save runs it again on every
// file the saved value references. For the generic rule set (Required,
// custom validators, ...) use Rules/ValidateFn.
func (i *FileUploadResolvable[T]) FileRules(rules ...*rules.FileRule) *FileUploadResolvable[T] {
	i.RulesArr = append(i.RulesArr, rules...)
	return i
}

// GetFilePondDriver returns the field's upload driver: the one it was given,
// or the local uploader on the storage paths of the app ctx's request belongs
// to.
func (i *FileUploadResolvable[T]) GetFilePondDriver(ctx *ctxform.Field[T]) files.FilePondDriver {
	if i.FilePondDriver != nil {
		return i.FilePondDriver
	}
	cfg := ctxbase.ConfigFor(ctx)
	return files.NewLocalFileUploader(cfg.RootFileTempStoragePath, cfg.RootFileStoragePath, false)
}

// Visibility decides whether the user may open or download each stored file:
// the upload route refuses the ones fn turns down (403). Such a file is still
// listed by name, and a save keeps it.
func (r *FileUploadResolvable[T]) Visibility(fn func(ctx *ctxform.Field[T], fileUID string) bool) *FileUploadResolvable[T] {
	r.VisibilityFn = fn
	return r
}

//func (i FileUploadResolvable[T])

// Other
func (fup *FileUploadResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*FileUploadResolvable[T], *FileUploadConcrete, *ctxform.Field[T]](
		ctx, resolvers.FileUploadResolver, fup,
	)
}

func (i *FileUploadResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return cloneFileUploadResolvable[T](i)
}

// cloneFileUploadResolvable copies an upload field, its value typed as To.
func cloneFileUploadResolvable[T core.Model](i *FileUploadResolvable[T]) *FileUploadResolvable[T] {
	return &FileUploadResolvable[T]{
		BaseFormFieldResolvable:    i.BaseFormFieldResolvable.Copy(),
		FileUploadConfigResolvable: i.FileUploadConfigResolvable.Copy(),
		PathStr:                    i.PathStr,
		DeletableBool:              i.DeletableBool,
		CaptureBool:                i.CaptureBool,
		CaptureModeStr:             i.CaptureModeStr,
		DraggableBool:              i.DraggableBool,
		MaxParallelUploadsInt:      i.MaxParallelUploadsInt,
		FilePondDriver:             i.FilePondDriver,
		VisibilityFn:               i.VisibilityFn,
		RulesArr:                   slices.Clone(i.RulesArr),
		setTempMaxFileCount:        i.setTempMaxFileCount,
		setTempMaxDirSize:          i.setTempMaxDirSize,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

func (r *FileUploadResolvable[T]) Relationship(relation field.Relationship) *FileUploadResolvable[T] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *FileUploadResolvable[T]) Live(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	return r
}

// LiveFn is a callback wrapper for Live
func (r *FileUploadResolvable[T]) LiveFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// LiveOnBlur makes this field live, as Live does, but a text field sends its change once, when the user leaves it,
// instead of while they type. A toggle, select or picker sends each change as it is made either way.
// LiveOnBlur(false) makes the field not live, as LiveOnBlurFn does when it returns false.
func (r *FileUploadResolvable[T]) LiveOnBlur(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, len(on) == 0 || on[0])
	return r
}

// LiveOnBlurFn is a callback wrapper for LiveOnBlur: the field is live on blur when it returns true, and not live
// otherwise.
func (r *FileUploadResolvable[T]) LiveOnBlurFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, value)
	return r
}

// Broadcast emits client-side field-change events for this field.
func (r *FileUploadResolvable[T]) Broadcast(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, len(on) == 0 || on[0])
	return r
}

// BroadcastFn is a callback wrapper for Broadcast.
func (r *FileUploadResolvable[T]) BroadcastFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, value)
	return r
}

// Debounce waits d after the last change before a Live field sends it, so a text field doesn't send a request
// per keystroke.
func (r *FileUploadResolvable[T]) Debounce(d time.Duration) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, uint(max(tools.Milliseconds(d), 0)))
	return r
}

// DebounceFn is a callback wrapper for Debounce
func (r *FileUploadResolvable[T]) DebounceFn(fn func(ctx *ctxform.Field[T]) (time.Duration, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, func(ctx *ctxform.Field[T]) (uint, error) {
		d, err := fn(ctx)
		return uint(max(tools.Milliseconds(d), 0)), err
	})
	return r
}

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName, "City" for Address.City.
func (r *FileUploadResolvable[T]) Label(label string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *FileUploadResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *FileUploadResolvable[T]) Tooltip(tip string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *FileUploadResolvable[T]) TooltipFn(fn func(ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *FileUploadResolvable[T]) Description(description string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *FileUploadResolvable[T]) DescriptionFn(fn func(ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// HideRequired hides the required indicator without changing validation.
func (r *FileUploadResolvable[T]) HideRequired(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, len(on) == 0 || on[0])
	return r
}

// HideRequiredFn is a callback wrapper for HideRequired.
func (r *FileUploadResolvable[T]) HideRequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *FileUploadResolvable[T]) DefaultValue(value string) *FileUploadResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "DefaultValue")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (string, error) {
		return value, nil
	}))
	return r
}

// DefaultValueAs is DefaultValue for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *FileUploadResolvable[T]) DefaultValueAs[S types.Value](value S) *FileUploadResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (S, error) {
		return value, nil
	}))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *FileUploadResolvable[T]) DefaultValueFn(fn func(ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "DefaultValueFn")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// DefaultValueFnAs is DefaultValueFn for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *FileUploadResolvable[T]) DefaultValueFnAs[S types.Value](fn func(ctx *ctxform.Field[T]) (S, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueFnAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (r *FileUploadResolvable[T]) Disabled(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, len(on) == 0 || on[0])
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *FileUploadResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (r *FileUploadResolvable[T]) ReadOnly(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, len(on) == 0 || on[0])
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *FileUploadResolvable[T]) ReadOnlyFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (r *FileUploadResolvable[T]) Dehydrated(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, len(on) == 0 || on[0])
	return r
}

// DehydratedFn is a callback wrapper for Dehydrated.
func (r *FileUploadResolvable[T]) DehydratedFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *FileUploadResolvable[T]) ColumnSpanFixed(spans int) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFixed(spans))
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *FileUploadResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&i.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *FileUploadResolvable[T]) ColumnSpan(spans map[string]int) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *FileUploadResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *FileUploadResolvable[T]) ColumnSpanFull(on ...bool) *FileUploadResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.ColumnSpanMap, map[string]int(nil))
		return r
	}
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the field spans the whole grid when it returns true, and
// one column otherwise.
func (r *FileUploadResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element. On a Live
// field they win over the live attributes Iridium adds (hx-trigger, say), so you can change how it refreshes. A
// class joins the element's own classes.
func (r *FileUploadResolvable[T]) Attributes(attributes templ.Attributes) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *FileUploadResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (r *FileUploadResolvable[T]) FormatStateUsing(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "FormatStateUsing")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// FormatStateUsingAs is FormatStateUsing for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *FileUploadResolvable[T]) FormatStateUsingAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "FormatStateUsingAs")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFill allows you to modify the field's state on initial form load.
func (r *FileUploadResolvable[T]) MutateStateBeforeFill(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "MutateStateBeforeFill")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFillAs is MutateStateBeforeFill for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *FileUploadResolvable[T]) MutateStateBeforeFillAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeFillAs")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidation allows you to modify the field's state prior to running validation Rules.
func (r *FileUploadResolvable[T]) MutateStateBeforeValidation(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "MutateStateBeforeValidation")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidationAs is MutateStateBeforeValidation for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *FileUploadResolvable[T]) MutateStateBeforeValidationAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeValidationAs")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback, but not its rules: they run when the form is
// validated.
func (r *FileUploadResolvable[T]) AfterStateUpdated(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "AfterStateUpdated")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedAs is AfterStateUpdated for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *FileUploadResolvable[T]) AfterStateUpdatedAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *FileUploadResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "AfterStateUpdatedAs")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// ValidationMessages words this field's validation messages itself. Each key is the catalogue key of the message it
// replaces ("validation.required", "validation.max_length", ...: the keys of translations.En), and each message may
// use the rule's arguments as the catalogue's does (%d, %s, or {0}, {1}), or leave them out. Keys it doesn't list, and
// empty messages, keep the catalogue's wording, and a custom rule's message is its own unless the rule builds it with
// rules.Message. Calling it again replaces the map. With config.TranslateText on, the messages are translated as
// labels are.
//
//	fields.NewInput[Product]("SKU").Required().MaxLength(12).ValidationMessages(map[string]string{
//		"validation.required":   "Every product needs a SKU",
//		"validation.max_length": "A SKU has at most %d characters",
//	})
func (r *FileUploadResolvable[T]) ValidationMessages(messages map[string]string) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// ValidationMessagesFn is a callback wrapper for ValidationMessages. Its messages are used as they are: translate them
// with i18n.Text if they need it.
func (r *FileUploadResolvable[T]) ValidationMessagesFn(messages func(ctx *ctxform.Field[T]) (map[string]string, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *FileUploadResolvable[T]) Inline(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, len(on) == 0 || on[0])
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *FileUploadResolvable[T]) InlineFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *FileUploadResolvable[T]) Hidden(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) == 0 || on[0])
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *FileUploadResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *FileUploadResolvable[T]) Visible(on ...bool) *FileUploadResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) > 0 && !on[0])
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *FileUploadResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, tools.NotFn(value))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *FileUploadResolvable[T]) In(allowed ...string) *FileUploadResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *FileUploadResolvable[T]) InFn(fn func(ctx *ctxform.Field[T]) (allowed []string, run bool, err error)) *FileUploadResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string]("InFn", fn)))
	return ir
}

// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *FileUploadResolvable[T]) NoImplicitRules(on ...bool) *FileUploadResolvable[T] {
	ir.ImplicitRulesBool = len(on) > 0 && !on[0]
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *FileUploadResolvable[T]) NotIn(disallowed ...string) *FileUploadResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *FileUploadResolvable[T]) NotInFn(fn func(ctx *ctxform.Field[T]) (disallowed []string, run bool, err error)) *FileUploadResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string]("NotInFn", fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *FileUploadResolvable[T]) Prohibited() *FileUploadResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *FileUploadResolvable[T]) ProhibitedFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ProhibitedFn", fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *FileUploadResolvable[T]) Prohibits(other string) *FileUploadResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *FileUploadResolvable[T]) ProhibitsFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *FileUploadResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string]("ProhibitsFn", fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label. Required(false) leaves the
// field optional, dropping the rule an earlier Required added.
func (r *FileUploadResolvable[T]) Required(on ...bool) *FileUploadResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.RequiredBool, false)
		r.ValidationRulesArr = rules.WithoutRequired(r.ValidationRulesArr)
		return r
	}
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *FileUploadResolvable[T]) RequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *FileUploadResolvable[T] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("RequiredFn", fn), rules.Required()))
	return r
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *FileUploadResolvable[T]) Rules(fns ...*rules.Rule) *FileUploadResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, fns...)
	return r
}

// RulesFn adds rules computed for each request, run alongside the field's other rules (Required, Rules, ...); it replaces none of them. The dynamic counterpart of Rules(...).
func (r *FileUploadResolvable[T]) RulesFn(fn func(ctx *ctxform.Field[T]) ([]*rules.Rule, error)) *FileUploadResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule]("RulesFn", fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *FileUploadResolvable[T]) Same(other string) *FileUploadResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *FileUploadResolvable[T]) SameFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *FileUploadResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string]("SameFn", fn)))
	return ir
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user.
func (ir *FileUploadResolvable[T]) ValidateFn(fn rules.CustomValidationCallback[T]) *FileUploadResolvable[T] {
	ir.CustomValidationRulesArr = append(ir.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// END GENERATED METHODS
