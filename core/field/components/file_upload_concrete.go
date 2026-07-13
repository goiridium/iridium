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
}

func (i *FileUploadConcrete) GetName() string {
	return i.DataPathStr
}

func (fuc *FileUploadConcrete) GetDebounceRate() string {
	return ""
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

	// temp
	var tempRules []*rules.FileRule
	tempRules = append(tempRules, rules.MaxFileSize(i.MaxFileSizeBytesInt))
	if i.MaxTempFileCountInt > 0 {
		tempRules = append(tempRules, rules.MaxFileCount(i.MaxTempFileCountInt))
	}
	tempRules = append(tempRules, rules.MaxDirSizeBytes(i.MaxTempDirBytesInt))

	if i.AllowedMimeTypesArr != nil && len(i.AllowedMimeTypesArr) != 0 {
		tempRules = append(tempRules, rules.AllowedMimeTypes(i.AllowedMimeTypesArr))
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
	if i.MaxStorageFileCountInt > 0 {
		storageRules = append(storageRules, rules.MaxFileCount(i.MaxStorageFileCountInt))
	}
	storageRules = append(storageRules, rules.MaxDirSizeBytes(i.MaxStorageDirSizeBytesInt))

	if i.AllowedMimeTypesArr != nil && len(i.AllowedMimeTypesArr) != 0 {
		storageRules = append(storageRules, rules.AllowedMimeTypes(i.AllowedMimeTypesArr))
	}
	if i.AllowedExtensionsArr != nil && len(i.AllowedExtensionsArr) != 0 {
		storageRules = append(storageRules, rules.AllowedExtensions(i.AllowedExtensionsArr))
	}
	if i.BlockedExtensionsArr != nil && len(i.BlockedExtensionsArr) != 0 {
		storageRules = append(storageRules, rules.BlockedExtensions(i.BlockedExtensionsArr))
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
	return true, nil
}
