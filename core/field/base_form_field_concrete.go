package field

import "github.com/iridiumgo/iridium/core/routes"

type BaseFormFieldConcrete struct {
	*BaseFieldConcrete
	CLive        bool
	CDebounce    string
	SlugResolver routes.SlugResolver
}

func NewBaseFormFieldConcrete(name string) *BaseFormFieldConcrete {
	return &BaseFormFieldConcrete{
		BaseFieldConcrete: NewBaseFieldConcrete(name),
		CDebounce:         "500",
	}
}

func (bfc *BaseFormFieldConcrete) IsLive() bool {
	return bfc.CLive
}

func (bfc *BaseFormFieldConcrete) GetDebounce() string {
	return bfc.CDebounce
}
