package fields

import (
	"errors"
	"github.com/goiridium/iridium/core/tools"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxrules"
	fieldConfig "github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/field/fields/nested"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/rules"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type FileUploadConcrete struct {
	*field.BaseFormFieldConcrete
	*nested.FileUploadConfigConcrete
	PathStr           string
	UploadEndpointStr string
	CaptureBool       bool
	CaptureModeStr    fieldConfig.FileUploadCapture
	DraggableBool     bool
	DeletableBool     bool
	// MaxParallelUploadsInt is how many files upload at once; 0 is FilePond's
	// default.
	MaxParallelUploadsInt int
	// InitialFiles describes the stored files the field holds, by ID.
	InitialFiles map[string]*files.FileReadData
	// PendingFiles describes the uploads the field holds that no save has
	// stored yet, by ID.
	PendingFiles map[string]*files.FileReadData
	Driver       files.FilePondDriver
	// FileRulesArr are the developer's own rules (FileRules), checked with
	// the built-in limits on every upload.
	FileRulesArr []*rules.FileRule
	// visibleFn is the field's Visibility check, bound to the request.
	visibleFn func(fileUID string) bool
}

// FileVisible reports whether the user may open or download the stored file
// fileUID: the field's Visibility check decides, and without one every file
// is visible.
func (i *FileUploadConcrete) FileVisible(fileUID string) bool {
	return i.visibleFn == nil || i.visibleFn(fileUID)
}

func (i *FileUploadConcrete) GetName() string {
	return i.DataPathStr
}

func (fuc *FileUploadConcrete) GetDebounceRate() string {
	return ""
}

// Path sets the storage path the uploaded files are stored under.
func (i *FileUploadConcrete) Path(path string) *FileUploadConcrete {
	i.PathStr = path
	return i
}

// MaxParallelUploads sets how many files the browser uploads at once.
func (i *FileUploadConcrete) MaxParallelUploads(count int) *FileUploadConcrete {
	i.MaxParallelUploadsInt = count
	return i
}

// Draggable enables drag-and-drop file uploads.
func (i *FileUploadConcrete) Draggable(on ...bool) *FileUploadConcrete {
	i.DraggableBool = len(on) == 0 || on[0]
	return i
}

// Multiple determines if the file upload should allow multiple files to be uploaded.
func (i *FileUploadConcrete) Multiple() *FileUploadConcrete {
	i.MultipleBool = true
	return i
}

// Accept determines the file types that can be uploaded.
// The browser's file picker and the server both read the list: see
// rules.AllowedMIMETypes for how sniffed content matches it ("image/*",
// text formats such as text/csv).
func (i *FileUploadConcrete) Accept(accept []string) *FileUploadConcrete {
	i.AllowedMIMETypesArr = accept
	return i
}

// Capture enables the `capture` api for this file upload.
// that attribute is generally used for mobile to allow users to open their camera.
func (i *FileUploadConcrete) Capture(on ...bool) *FileUploadConcrete {
	i.CaptureBool = len(on) == 0 || on[0]
	return i
}

// NoCapture disables the `capture` api for this file upload.
func (i *FileUploadConcrete) NoCapture(on ...bool) *FileUploadConcrete {
	i.CaptureBool = len(on) > 0 && !on[0]
	return i
}

// MaxSizeBytes sets the largest size of each file, in bytes. 0 is no limit of the field's own.
func (i *FileUploadConcrete) MaxSizeBytes(size int64) *FileUploadConcrete {
	i.MaxFileSizeBytesInt = size
	return i
}

// StorageMaxFileCount determines the maximum number of files that can be stored.
func (i *FileUploadConcrete) StorageMaxFileCount(count int) *FileUploadConcrete {
	i.MaxStorageFileCountInt = count
	return i
}

// TempMaxFileCount determines the maximum number of files that can be uploaded before being stored.
func (i *FileUploadConcrete) TempMaxFileCount(count int) *FileUploadConcrete {
	i.MaxTempFileCountInt = count
	return i
}

// StorageMaxDirSize determines the maximum size in bytes of the stored files.
func (i *FileUploadConcrete) StorageMaxDirSize(max int64) *FileUploadConcrete {
	i.MaxStorageDirSizeBytesInt = max
	return i
}

// TempMaxDirSize determines the maximum size in bytes of the uploaded files before being stored.
func (i *FileUploadConcrete) TempMaxDirSize(max int64) *FileUploadConcrete {
	i.MaxTempDirBytesInt = max
	return i
}

// MaxFilenameLength determines the maximum allowed filename length.
func (i *FileUploadConcrete) MaxFilenameLength(length int) *FileUploadConcrete {
	i.MaxFilenameLengthInt = length
	return i
}

// BlockedExtensions prevents files with the given extensions from being uploaded.
func (i *FileUploadConcrete) BlockedExtensions(extensions []string) *FileUploadConcrete {
	i.BlockedExtensionsArr = extensions
	return i
}

// AllowedExtensions restricts uploads to files with the given extensions.
func (i *FileUploadConcrete) AllowedExtensions(extensions []string) *FileUploadConcrete {
	i.AllowedExtensionsArr = extensions
	return i
}

// AllowedMIMETypes restricts uploads to files with the given mime types.
// The browser's file picker and the server both read the list: see
// rules.AllowedMIMETypes for how sniffed content matches it ("image/*",
// text formats such as text/csv).
func (i *FileUploadConcrete) AllowedMIMETypes(mimeTypes []string) *FileUploadConcrete {
	i.AllowedMIMETypesArr = mimeTypes
	return i
}

// Other

func (i *FileUploadConcrete) Component() templ.Component {
	if i.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(viewname.FormFileUpload, i)
}

func (i *FileUploadConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()
	// The upload route counts files one upload at a time; the saved value
	// can still reference more, so the count is checked on it too.
	if i.MaxStorageFileCountInt > 0 {
		outRules = append(outRules, rules.ArrayMaxCount(i.MaxStorageFileCountInt))
	}
	return outRules
}

// formRoomBytes is what an upload's request keeps free beside its file: the
// form's state and its other values are sent with every upload.
const formRoomBytes = 1 << 20

// UploadLimit returns the largest file, in bytes, that can reach an upload
// field: the field's own limit, or what a request of at most request bytes
// (the config's MaxMultiPartFormSizeBytes) has room for beside the rest of the
// form when that is smaller. A limit of 0 is none.
func UploadLimit(own, request int64) int64 {
	if request <= 0 {
		return own
	}
	carried := request - min(formRoomBytes, request/8)
	if own <= 0 || own > carried {
		return carried
	}
	return own
}

// UploadRefusedError reports an upload the field's limits refuse. Its
// message is the rule's, written for the user.
type UploadRefusedError struct {
	Err error
}

func (e *UploadRefusedError) Error() string { return e.Err.Error() }

func (e *UploadRefusedError) Unwrap() error { return e.Err }

// uploadRefused wraps a rule's refusal for the user. Only a validation
// error carries a message written for them; any other error (a lookup that
// failed inside a developer's rule) is the server's and is returned as it
// is, so the route logs it and answers with a generic message.
func uploadRefused(err error) error {
	var invalid *rules.ValidationError
	if errors.As(err, &invalid) {
		return &UploadRefusedError{Err: invalid}
	}
	return err
}

// Validate checks the files a draft is uploading against the field's limits
// before the driver stores them. owner is the draft whose temporary files
// the upload joins.
func (i *FileUploadConcrete) Validate(ctx ctxrules.ICtxRule, fs []*files.FileMetadata, owner string) (bool, error) {
	if !i.MultipleBool && len(fs) > 1 {
		return false, uploadRefused(rules.NewValidationError(rules.Message(ctx, "validation.single")))
	}
	// Uploads wait in the draft's own temporary directory until the form is
	// saved, so the temporary limits count that draft's files: other drafts'
	// uploads are kept apart and must not count against this one.
	reqCtx := ctxrules.Context(ctx)
	draftFiles, err := i.Driver.ListTempFiles(reqCtx, i.PathStr, owner)
	if err != nil {
		return false, err
	}
	// Only a limit on the whole directory's size needs its listing;
	// otherwise the files the field references are looked up.
	var storageFiles map[string]*files.FileReadData
	if i.MaxStorageDirSizeBytesInt > 0 {
		storageFiles, err = i.Driver.ListStorageFiles(reqCtx, i.PathStr)
	} else {
		storageFiles, err = files.StoredFiles(reqCtx, i.Driver, i.PathStr, i.GetValue()...)
	}
	if err != nil {
		return false, err
	}

	var newFiles []rules.FileRuleData
	for _, t := range fs {
		newFiles = append(newFiles, t)
	}

	var draftTempFiles []rules.FileRuleData
	for _, t := range draftFiles {
		draftTempFiles = append(draftTempFiles, t)
	}
	draftTempFiles = append(draftTempFiles, newFiles...)

	var allStorageFiles []rules.FileRuleData
	for _, t := range storageFiles {
		allStorageFiles = append(allStorageFiles, t)
	}
	allStorageFiles = append(allStorageFiles, newFiles...)

	// The file count limit applies to this field's value, not to every
	// record sharing the storage directory: the stored and pending files it
	// references, and the new ones. The draft's directory is shared by every
	// field with the same path, so its other files are not this field's. The
	// saved value is counted again on save. The directory size limit stays
	// directory-wide because it guards the disk.
	// A single-file field's upload replaces the file it holds, so only the
	// new one counts; the temporary limits below still count the draft's
	// uploads, and the saved value is still counted on save.
	var fieldStorageFiles []rules.FileRuleData
	if i.MultipleBool {
		for _, t := range referencedFiles(storageFiles, i.GetValue()) {
			fieldStorageFiles = append(fieldStorageFiles, t)
		}
		for _, t := range referencedFiles(draftFiles, i.GetValue()) {
			fieldStorageFiles = append(fieldStorageFiles, t)
		}
	}
	fieldStorageFiles = append(fieldStorageFiles, newFiles...)

	if i.MaxStorageFileCountInt > 0 {
		if err := rules.MaxFileCount(i.MaxStorageFileCountInt).ValidationCallback(ctx, fieldStorageFiles); err != nil {
			return false, uploadRefused(err)
		}
	}
	// Size, type and name limits judge the new upload only. Stored files were
	// checked when they were uploaded, and the directory is shared with other
	// records and fields, so a file there must not block this upload.
	for _, rule := range i.perFileRules() {
		if err := rule.ValidationCallback(ctx, newFiles); err != nil {
			return false, uploadRefused(err)
		}
	}
	// A size or count limit of 0 is off.
	if i.MaxStorageDirSizeBytesInt > 0 {
		if err := rules.MaxDirSizeBytes(i.MaxStorageDirSizeBytesInt).ValidationCallback(ctx, allStorageFiles); err != nil {
			return false, uploadRefused(err)
		}
	}
	if i.MaxTempFileCountInt > 0 {
		if err := rules.MaxFileCount(i.MaxTempFileCountInt).ValidationCallback(ctx, draftTempFiles); err != nil {
			return false, uploadRefused(err)
		}
	}
	if i.MaxTempDirBytesInt > 0 {
		if err := rules.MaxDirSizeBytes(i.MaxTempDirBytesInt).ValidationCallback(ctx, draftTempFiles); err != nil {
			return false, uploadRefused(err)
		}
	}
	// The developer's rules see this field's files with the draft's pending
	// uploads, so a count rule counts the field; a per-file rule sees the new
	// upload only.
	for _, fileRule := range i.FileRulesArr {
		if fileRule == nil || fileRule.ValidationCallback == nil {
			continue
		}
		checked := fieldStorageFiles
		if fileRule.PerFile {
			checked = newFiles
		}
		if err := fileRule.ValidationCallback(ctx, checked); err != nil {
			return false, uploadRefused(err)
		}
	}
	return true, nil
}

// perFileRules returns the built-in limits that judge each file on its own:
// size, type and name.
func (i *FileUploadConcrete) perFileRules() []*rules.FileRule {
	var perFileRules []*rules.FileRule
	if i.MaxFileSizeBytesInt > 0 {
		perFileRules = append(perFileRules, rules.MaxFileSize(i.MaxFileSizeBytesInt))
	}
	if len(i.AllowedMIMETypesArr) != 0 {
		perFileRules = append(perFileRules, rules.AllowedMIMETypes(i.AllowedMIMETypesArr, i.AcceptLabelsArr...))
	}
	if len(i.AllowedExtensionsArr) != 0 {
		perFileRules = append(perFileRules, rules.AllowedExtensions(i.AllowedExtensionsArr))
	}
	if len(i.BlockedExtensionsArr) != 0 {
		perFileRules = append(perFileRules, rules.BlockedExtensions(i.BlockedExtensionsArr))
	}
	if i.MaxFilenameLengthInt > 0 {
		perFileRules = append(perFileRules, rules.MaxFilenameLength(i.MaxFilenameLengthInt))
	}
	return perFileRules
}

// ValidateSave checks the files a save leaves in this field against the
// field's rules as they stand for the submitted form. claimed are the
// draft's uploads the save brings in: the per-file limits and per-file
// FileRules judge each of them. referenced are all the files the saved value
// points at, stored and claimed: the other FileRules (counts, total size)
// judge them together. The upload route judged each upload under the limits
// of the field and form it was sent to, against the files of that moment, so
// uploads sent together, or through another field with the same Path, all
// passed. A *rules.ValidationError carries the message for the user; any
// other error is the server's.
func (i *FileUploadConcrete) ValidateSave(ctx ctxrules.ICtxRule, claimed, referenced []rules.FileRuleData) error {
	if len(claimed) > 0 {
		for _, rule := range i.perFileRules() {
			if err := rule.ValidationCallback(ctx, claimed); err != nil {
				return err
			}
		}
	}
	for _, fileRule := range i.FileRulesArr {
		if fileRule == nil || fileRule.ValidationCallback == nil {
			continue
		}
		checked := referenced
		if fileRule.PerFile {
			if len(claimed) == 0 {
				continue
			}
			checked = claimed
		}
		if err := fileRule.ValidationCallback(ctx, checked); err != nil {
			return err
		}
	}
	return nil
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// Label allows you to set a custom label for your field.
func (c *FileUploadConcrete) Label(label string) *FileUploadConcrete {
	c.LabelStr = label
	return c
}

// Tooltip is a method to set the tooltip for a particular field
func (c *FileUploadConcrete) Tooltip(tip string) *FileUploadConcrete {
	c.TooltipStr = tip
	return c
}

// Description is a method to set the description for a particular field
func (c *FileUploadConcrete) Description(description string) *FileUploadConcrete {
	c.DescriptionStr = description
	return c
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label.
func (c *FileUploadConcrete) Required(on ...bool) *FileUploadConcrete {
	c.RequiredBool = len(on) == 0 || on[0]
	return c
}

// HideRequired hides the required indicator without changing validation.
func (c *FileUploadConcrete) HideRequired(on ...bool) *FileUploadConcrete {
	c.HideRequiredBool = len(on) == 0 || on[0]
	return c
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (c *FileUploadConcrete) Disabled(on ...bool) *FileUploadConcrete {
	c.DisabledBool = len(on) == 0 || on[0]
	return c
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (c *FileUploadConcrete) ReadOnly(on ...bool) *FileUploadConcrete {
	c.ReadOnlyBool = len(on) == 0 || on[0]
	return c
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (c *FileUploadConcrete) Dehydrated(on ...bool) *FileUploadConcrete {
	c.DehydratedBool = len(on) == 0 || on[0]
	return c
}

// DefaultValue allows you to set a default value for your field.
func (c *FileUploadConcrete) DefaultValue(value string) *FileUploadConcrete {
	c.DefaultValueArr = []string{value}
	return c
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (c *FileUploadConcrete) Live(on ...bool) *FileUploadConcrete {
	c.LiveBool = len(on) == 0 || on[0]
	return c
}

// Debounce waits d after the last change before a Live field sends it.
func (c *FileUploadConcrete) Debounce(d time.Duration) *FileUploadConcrete {
	c.DebounceMsInt = uint(max(tools.Milliseconds(d), 0))
	return c
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (c *FileUploadConcrete) ColumnSpan(spans any) *FileUploadConcrete {
	c.BaseFieldConcrete.ColumnSpan(spans)
	return c
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (c *FileUploadConcrete) ColumnSpanFixed(spans int) *FileUploadConcrete {
	c.ColumnSpanMap = map[string]int{"xs": spans}
	return c
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (c *FileUploadConcrete) ColumnSpanFull(on ...bool) *FileUploadConcrete {
	if len(on) > 0 && !on[0] {
		c.ColumnSpanMap = nil
		return c
	}
	c.ColumnSpanMap = map[string]int{}
	return c
}

// Attributes allows you to provide custom attributes applied inline to your field's element.
func (c *FileUploadConcrete) Attributes(attributes templ.Attributes) *FileUploadConcrete {
	c.AttributesMap = attributes
	return c
}

// Inline will make your label sit inline with the field input instead of above it.
func (c *FileUploadConcrete) Inline(on ...bool) *FileUploadConcrete {
	c.InlineBool = len(on) == 0 || on[0]
	return c
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (c *FileUploadConcrete) Hidden(on ...bool) *FileUploadConcrete {
	c.HiddenBool = len(on) == 0 || on[0]
	return c
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (c *FileUploadConcrete) Visible(on ...bool) *FileUploadConcrete {
	c.HiddenBool = len(on) > 0 && !on[0]
	return c
}

// NoImplicitRules disables any automatically-applied validation rules for this field.
func (c *FileUploadConcrete) NoImplicitRules(on ...bool) *FileUploadConcrete {
	c.ImplicitRulesBool = len(on) > 0 && !on[0]
	return c
}

// END GENERATED METHODS

// referencedFiles returns the stored files whose IDs appear in value, so a
// field only ever sees the uploads its own record points at.
func referencedFiles(stored map[string]*files.FileReadData, value []string) map[string]*files.FileReadData {
	out := make(map[string]*files.FileReadData, len(value))
	for _, id := range value {
		if data, ok := stored[id]; ok {
			out[id] = data
		}
	}
	return out
}
