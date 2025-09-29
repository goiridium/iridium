package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
)

type DateTimeConcrete struct {
	field.BaseFormFieldConcrete
	ModeConst config.FlatpickrMode
	// CustomConfig allows you to pass a raw map of flatpickr options for full control.
	// OptionsRandom here will override the defaults set by the Mode shorthand.
	// See https://flatpickr.js.org/options/ for all available options.
	CustomConfigMap map[string]any
}

func (cr *DateTimeConcrete) GetDebounceRate() string {
	return cr.CDebounce
}

func NewDateTimeConcrete(name string) *DateTimeConcrete {
	return &DateTimeConcrete{
		BaseFormFieldConcrete: field.BaseFormFieldConcrete{
			BaseFieldConcrete: field.BaseFieldConcrete{
				NameStr: name,
			},
		},
		ModeConst:       config.ModeSingle,
		CustomConfigMap: make(map[string]any),
	}
}

func (dt *DateTimeConcrete) GetConfig() map[string]interface{} {
	configMap := make(map[string]interface{})

	switch dt.ModeConst {
	case config.ModeDateTime:
		configMap["enableTime"] = true
		configMap["dateFormat"] = "Y-m-d H:i"
		configMap["mode"] = "single"
	case config.ModeMultiple:
		configMap["mode"] = "multiple"
		configMap["dateFormat"] = "Y-m-d"
	case config.ModeRange:
		configMap["mode"] = "range"
		configMap["dateFormat"] = "Y-m-d"
	case config.ModeSingle:
		fallthrough
	default:
		configMap["mode"] = "single"
		configMap["dateFormat"] = "Y-m-d"
	}

	// Merge the user's custom config. This allows overriding the defaults.
	if dt.CustomConfigMap != nil {
		for key, value := range dt.CustomConfigMap {
			configMap[key] = value
		}
	}

	return configMap
}

func (cr *DateTimeConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.DateTimePicker, cr)
}
