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
	*files.FileUploadConfig
	CaptureBool   bool
	DraggableBool bool
	InitialFiles  []files.IFileUploadFile
}

func (fuc *FileUploadConcrete) GetDebounceRate() string {
	return ""
}

// Other

func (i *FileUploadConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FileUpload, i)
}

func (i *FileUploadConcrete) GetUploadConfig() *files.FileUploadConfig {
	return i.FileUploadConfig
}
