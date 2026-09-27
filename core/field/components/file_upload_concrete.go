package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/field/components/nested"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type FileUploadConcrete struct {
	*field.BaseFormFieldConcrete
	*nested.FileUploadConfigConcrete
	PathStr           string
	UploadEndpointStr string
	CaptureBool       bool
	DraggableBool     bool
	InitialFiles      map[string]*files.FileReadData
	Driver            files.FilePondDriver
	// FileRulesArr are the developer's own rules (FileRules), checked with
	// the built-in limits on every upload.
	FileRulesArr []*rules.FileRule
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

// Draggable enables drag-and-drop file uploads.
func (i *FileUploadConcrete) Draggable() *FileUploadConcrete {
	i.DraggableBool = true
	return i
}

// Multiple determines if the file upload should allow multiple files to be uploaded.
func (i *FileUploadConcrete) Multiple() *FileUploadConcrete {
	i.MultipleBool = true
	return i
}

// Accept determines the file types that can be uploaded.
func (i *FileUploadConcrete) Accept(accept []string) *FileUploadConcrete {
	i.AllowedMIMETypesArr = accept
	return i
}

// Capture enables the `capture` api for this file upload.
// that attribute is generally used for mobile to allow users to open their camera.
func (i *FileUploadConcrete) Capture() *FileUploadConcrete {
	i.CaptureBool = true
	return i
}

// NoCapture disables the `capture` api for this file upload.
func (i *FileUploadConcrete) NoCapture() *FileUploadConcrete {
	i.CaptureBool = false
	return i
}

// MaxSizeBytes determines the maximum size of the file in bytes. Rule applies to all files if Multiple is enabled.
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
func (i *FileUploadConcrete) AllowedMIMETypes(mimeTypes []string) *FileUploadConcrete {
	i.AllowedMIMETypesArr = mimeTypes
	return i
}

// Other

func (i *FileUploadConcrete) Component() templ.Component {
	if i.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormFileUpload, i)
}

func (i *FileUploadConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	return i.BaseFormFieldConcrete.GenerateImplicitRules()
}

func (i *FileUploadConcrete) Validate(ctx ctxRules.ICtxRule, fs []*files.FileMetadata) (bool, error) {
	// combine the proposed files with the existing temp and storage files
	tmpFiles, err := i.Driver.ListTempFiles(i.PathStr)
	if err != nil {
		return false, err
	}
	storageFiles, err := i.Driver.ListStorageFiles(i.PathStr)
	if err != nil {
		return false, err
	}

	var allTempFiles []rules.FileRuleData
	for _, t := range tmpFiles {
		allTempFiles = append(allTempFiles, t)
	}
	for _, t := range fs {
		allTempFiles = append(allTempFiles, t)
	}

	var allStorageFiles []rules.FileRuleData
	for _, t := range storageFiles {
		allStorageFiles = append(allStorageFiles, t)
	}
	for _, t := range fs {
		allStorageFiles = append(allStorageFiles, t)
	}

	// The file count limit applies to this field's value, not to every
	// record sharing the storage directory. The directory size limit stays
	// directory-wide because it guards the disk.
	var fieldStorageFiles []rules.FileRuleData
	for _, t := range referencedFiles(storageFiles, i.GetValue()) {
		fieldStorageFiles = append(fieldStorageFiles, t)
	}
	for _, t := range fs {
		fieldStorageFiles = append(fieldStorageFiles, t)
	}

	// temp
	var tempRules []*rules.FileRule
	tempRules = append(tempRules, rules.MaxFileSize(i.MaxFileSizeBytesInt))
	if i.MaxTempFileCountInt > 0 {
		tempRules = append(tempRules, rules.MaxFileCount(i.MaxTempFileCountInt))
	}
	tempRules = append(tempRules, rules.MaxDirSizeBytes(i.MaxTempDirBytesInt))

	if i.AllowedMIMETypesArr != nil && len(i.AllowedMIMETypesArr) != 0 {
		tempRules = append(tempRules, rules.AllowedMIMETypes(i.AllowedMIMETypesArr))
	}
	if i.AllowedExtensionsArr != nil && len(i.AllowedExtensionsArr) != 0 {
		tempRules = append(tempRules, rules.AllowedExtensions(i.AllowedExtensionsArr))
	}
	if i.BlockedExtensionsArr != nil && len(i.BlockedExtensionsArr) != 0 {
		tempRules = append(tempRules, rules.BlockedExtensions(i.BlockedExtensionsArr))
	}

	// storage
	var storageRules []*rules.FileRule
	storageRules = append(storageRules, rules.MaxFileSize(i.MaxFileSizeBytesInt))
	storageRules = append(storageRules, rules.MaxDirSizeBytes(i.MaxStorageDirSizeBytesInt))

	if i.AllowedMIMETypesArr != nil && len(i.AllowedMIMETypesArr) != 0 {
		storageRules = append(storageRules, rules.AllowedMIMETypes(i.AllowedMIMETypesArr))
	}
	if i.AllowedExtensionsArr != nil && len(i.AllowedExtensionsArr) != 0 {
		storageRules = append(storageRules, rules.AllowedExtensions(i.AllowedExtensionsArr))
	}
	if i.BlockedExtensionsArr != nil && len(i.BlockedExtensionsArr) != 0 {
		storageRules = append(storageRules, rules.BlockedExtensions(i.BlockedExtensionsArr))
	}

	if i.MaxStorageFileCountInt > 0 {
		if err := rules.MaxFileCount(i.MaxStorageFileCountInt).ValidationCallback(ctx, fieldStorageFiles); err != nil {
			return false, err
		}
	}
	for _, storageRule := range storageRules {
		if err := storageRule.ValidationCallback(ctx, allStorageFiles); err != nil {
			return false, err
		}
	}
	for _, tempRule := range tempRules {
		if err := tempRule.ValidationCallback(ctx, allTempFiles); err != nil {
			return false, err
		}
	}
	// The developer's rules see this field's files with the new upload, so
	// a count rule counts the field and a type rule checks the new file.
	for _, fileRule := range i.FileRulesArr {
		if fileRule == nil || fileRule.ValidationCallback == nil {
			continue
		}
		if err := fileRule.ValidationCallback(ctx, fieldStorageFiles); err != nil {
			return false, err
		}
	}
	return true, nil
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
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
func (c *FileUploadConcrete) Required() *FileUploadConcrete {
	c.RequiredBool = true
	return c
}

// HideRequired hides the required indicator without changing validation.
func (c *FileUploadConcrete) HideRequired() *FileUploadConcrete {
	c.HideRequiredBool = true
	return c
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (c *FileUploadConcrete) Disabled() *FileUploadConcrete {
	c.DisabledBool = true
	return c
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (c *FileUploadConcrete) ReadOnly() *FileUploadConcrete {
	c.ReadOnlyBool = true
	return c
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model.
func (c *FileUploadConcrete) Dehydrated() *FileUploadConcrete {
	c.DehydratedBool = true
	return c
}

// DefaultValue allows you to set a default value for your field.
func (c *FileUploadConcrete) DefaultValue(value string) *FileUploadConcrete {
	c.DefaultValueArr = []string{value}
	return c
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (c *FileUploadConcrete) Live() *FileUploadConcrete {
	c.LiveBool = true
	return c
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (c *FileUploadConcrete) DebounceMs(debounce uint) *FileUploadConcrete {
	c.DebounceMsInt = debounce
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
func (c *FileUploadConcrete) ColumnSpanFull() *FileUploadConcrete {
	c.ColumnSpanMap = map[string]int{}
	return c
}

// Attributes allows you to provide custom attributes applied inline to your field's element.
func (c *FileUploadConcrete) Attributes(attributes templ.Attributes) *FileUploadConcrete {
	c.AttributesMap = attributes
	return c
}

// Inline will make your label sit inline with the field input instead of above it.
func (c *FileUploadConcrete) Inline() *FileUploadConcrete {
	c.InlineBool = true
	return c
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (c *FileUploadConcrete) Hidden() *FileUploadConcrete {
	c.HiddenBool = true
	return c
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (c *FileUploadConcrete) Visible(con ...bool) *FileUploadConcrete {
	if len(con) > 0 {
		c.HiddenBool = !con[0]
		return c
	}
	c.HiddenBool = false
	return c
}

// NoImplicitRules disables any automatically-applied validation rules for this field.
func (c *FileUploadConcrete) NoImplicitRules() *FileUploadConcrete {
	c.ImplicitRulesBool = false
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
