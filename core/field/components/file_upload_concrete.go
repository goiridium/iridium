package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/field/components/nested"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type FileUploadConcrete struct {
	*field.BaseFormFieldConcrete
	*nested.FileUploadConfigConcrete
	UploadEndpointStr string
	CaptureBool       bool
	DraggableBool     bool
	InitialFiles      []string // TODO - update so we can load in files from storage
}

func (fuc *FileUploadConcrete) GetDebounceRate() string {
	return ""
}

// Other

func (i *FileUploadConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FileUpload, i)
}

//func (i *FileUploadConcrete) GetUploadConfig() *files.FileUploadConfig {
//	return i.FileUploadConfig
//}
