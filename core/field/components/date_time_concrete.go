package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
)

// FlatpickrMode defines the type for different picker modes.
type FlatpickrMode string

const (
	// ModeSingle selects a single date.
	ModeSingle FlatpickrMode = "single"
	// ModeDateTime selects a single date with time.
	ModeDateTime FlatpickrMode = "datetime"
	// ModeMultiple selects multiple dates.
	ModeMultiple FlatpickrMode = "multiple"
	// ModeRange selects a date range.
	ModeRange FlatpickrMode = "range"
)

type FlatpickrConfig struct {
	// Mode is a shorthand for common configurations (e.g., ModeSingle, ModeDateTime).
	Mode FlatpickrMode
	// CustomConfig allows you to pass a raw map of flatpickr options for full control.
	// Options here will override the defaults set by the Mode shorthand.
	// See https://flatpickr.js.org/options/ for all available options.
	CustomConfig map[string]interface{}
}

type DateTimeConcrete struct {
	field.BaseFormFieldConcrete
	Config FlatpickrConfig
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
		Config: FlatpickrConfig{
			Mode: ModeRange,
		},
	}
}

func (dt *DateTimeConcrete) GetConfig() map[string]interface{} {
	// Start with a base map.
	configMap := make(map[string]interface{})

	dt.Config.Mode = ModeMultiple
	// 1. Apply defaults based on the shorthand Mode.
	switch dt.Config.Mode {
	case ModeDateTime:
		configMap["enableTime"] = true
		configMap["dateFormat"] = "Y-m-d H:i"
		configMap["mode"] = "single"
	case ModeMultiple:
		configMap["mode"] = "multiple"
		configMap["dateFormat"] = "Y-m-d"
	case ModeRange:
		configMap["mode"] = "range"
		configMap["dateFormat"] = "Y-m-d"
	case ModeSingle:
		fallthrough // Fallthrough to default for a standard single date picker.
	default:
		configMap["mode"] = "single"
		configMap["dateFormat"] = "Y-m-d"
	}

	// 2. Merge the user's custom config. This allows overriding the defaults.
	if dt.Config.CustomConfig != nil {
		for key, value := range dt.Config.CustomConfig {
			configMap[key] = value
		}
	}

	return configMap
}

func (cr *DateTimeConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.DateTimePicker, cr)
}
