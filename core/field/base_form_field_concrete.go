package field

import (
	"strings"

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
	// ValidationMessagesMap is the field's own wording for validation
	// messages, by catalogue key (ValidationMessages), for rules that run
	// on a context the field did not resolve on, such as an upload's.
	ValidationMessagesMap map[string]string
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

// ValidationMessage returns the field's own wording for the validation message
// with a catalogue key, and whether it has one, for messages written once the
// field has resolved (ctxrules.IValidationMessages).
func (bfc *BaseFormFieldConcrete) ValidationMessage(key string) (string, bool) {
	message := bfc.ValidationMessagesMap[key]
	return message, strings.TrimSpace(message) != ""
}
