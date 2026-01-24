package components

import (
	"github.com/a-h/templ"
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
	StoragePathStr    string
	UploadEndpointStr string
	CaptureBool       bool
	DraggableBool     bool
	InitialFiles      map[string]files.FileReadData
}

func (i *FileUploadConcrete) GetName() string {
	return i.FormPathNameStr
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
