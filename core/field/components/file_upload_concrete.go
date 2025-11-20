package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/files"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type FileUploadConcrete struct {
	*field.BaseFormFieldConcrete
	MultipleBool        bool
	AcceptStr           []string
	CaptureBool         bool
	MaxFileSizeBytesInt int64
	MaxFilesInt         int
	AsyncBool           bool
	DraggableBool       bool
	InitialFiles        []files.IFileUploadFile
}

func (fuc *FileUploadConcrete) GetDebounceRate() string {
	return ""
}

// Other

func (i *FileUploadConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FileUpload, i)
}

func (i *FileUploadConcrete) GetUploadConfig() *files.FileUploadConfig {
	defaultConfig := files.NewFileUploadConfig()
	defaultConfig.MaxFileCount = i.MaxFilesInt
	defaultConfig.MaxFileSizeBytes = i.MaxFileSizeBytesInt
	defaultConfig.MaxFileCount = i.MaxFileCount
	defaultConfig.MinFileCount = i.MinFileCount
	defaultConfig.BlockedExtensions = i.BlockedExtensions
	defaultConfig.AllowedMimeTypes = i.AcceptStr
	return defaultConfig
}
