package field

import (
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/routes"
)

type BaseFormFieldConcrete struct {
	*BaseFieldConcrete
	LiveBool bool
	// LiveOnBlurBool sends a live field's change when the user leaves the
	// field instead of while they type.
	LiveOnBlurBool bool
	DebounceMsInt  uint
	SlugResolver   routes.SlugResolver
}

func NewBaseFormFieldConcrete(name string) *BaseFormFieldConcrete {
	return &BaseFormFieldConcrete{
		BaseFieldConcrete: NewBaseFieldConcrete(name),
		// Resolving a field gives it its app's InputDebounceMs.
		DebounceMsInt: config.DefaultInputDebounceMs,
	}
}

func (bfc *BaseFormFieldConcrete) IsLive() bool {
	return bfc.LiveBool
}

func (bfc *BaseFormFieldConcrete) IsLiveOnBlur() bool {
	return bfc.LiveOnBlurBool
}

func (bfc *BaseFormFieldConcrete) GetDebounce() uint {
	return bfc.DebounceMsInt
}
