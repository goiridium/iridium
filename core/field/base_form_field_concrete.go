package field

import "github.com/iridiumgo/iridium/core/routes"

type BaseFormFieldConcrete struct {
	*BaseFieldConcrete
	LiveBool      bool
	DebounceMsInt uint
	SlugResolver  routes.SlugResolver
}

func NewBaseFormFieldConcrete(name string) *BaseFormFieldConcrete {
	return &BaseFormFieldConcrete{
		BaseFieldConcrete: NewBaseFieldConcrete(name),
		DebounceMsInt:     500,
	}
}

func (bfc *BaseFormFieldConcrete) IsLive() bool {
	return bfc.LiveBool
}

func (bfc *BaseFormFieldConcrete) GetDebounce() uint {
	return bfc.DebounceMsInt
}
