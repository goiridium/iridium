package components

import (
	"github.com/a-h/templ"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
)

type DateTimeConcrete struct {
	*field.BaseFormFieldConcrete
	*field2.DateTimeBlock
}

func NewDateTimeConcrete(name string) *DateTimeConcrete {
	return &DateTimeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		DateTimeBlock:         field2.NewDateTimeBlock(),
	}
}

func (dt *DateTimeConcrete) GetCustomConfig() map[string]interface{} {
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
	return bootstrap.MustResolveTypedView(views.FormDateTimePicker, cr)
}
