package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"gorm.io/gorm"
)

type DateFilterConcrete[T core.Model] struct {
	UniversalFilter[T]
	LabelStr        string
	PlaceholderStr  string
	ModeConst       config.FlatpickrMode
	DisabledBool    bool
	CustomConfigMap map[string]any
}

func NewDateFilterConcrete[T core.Model](name string) *DateFilterConcrete[T] {
	return &DateFilterConcrete[T]{
		UniversalFilter: *NewUniversalFilter[T](name),
	}
}

// Local

func (dt *DateFilterConcrete[T]) Label(label string) *DateFilterConcrete[T] {
	dt.LabelStr = label
	return dt
}

func (dt *DateFilterConcrete[T]) Mode(mode config.FlatpickrMode) *DateFilterConcrete[T] {
	dt.ModeConst = mode
	return dt
}

func (dt *DateFilterConcrete[T]) Disabled(disabled bool) *DateFilterConcrete[T] {
	dt.DisabledBool = disabled
	return dt
}

func (dt *DateFilterConcrete[T]) CustomConfig(configMap map[string]any) *DateFilterConcrete[T] {
	dt.CustomConfigMap = configMap
	return dt
}

func (dt *DateFilterConcrete[T]) Placeholder(placeholder string) *DateFilterConcrete[T] {
	dt.PlaceholderStr = placeholder
	return dt
}

func (dt *DateFilterConcrete[T]) GetConfig() map[string]any {
	configMap := make(map[string]any)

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

// Inherited

func (dt *DateFilterConcrete[T]) Pinned() *DateFilterConcrete[T] {
	dt.PinnedBool = true
	return dt
}

func (dt *DateFilterConcrete[T]) AboveTable() *DateFilterConcrete[T] {
	dt.AboveTableBool = true
	return dt
}

func (dt *DateFilterConcrete[T]) GormQuery(fn func(query *gorm.DB, ctx context.FilterQueryContext)) *DateFilterConcrete[T] {
	dt.GormQueryFn = fn
	return dt
}

// View Interface

func (dt *DateFilterConcrete[T]) GetName() string {
	return dt.Key
}

func (dt *DateFilterConcrete[T]) GetLabel() string {
	return dt.LabelStr
}

func (dt *DateFilterConcrete[T]) GetMode() string {
	return dt.ModeConst.String()
}

func (dt *DateFilterConcrete[T]) GetCustomConfig() map[string]any {
	return dt.CustomConfigMap
}

func (dt *DateFilterConcrete[T]) IsDisabled() bool {
	return dt.DisabledBool
}

func (dt *DateFilterConcrete[T]) GetPlaceholder() string {
	return dt.PlaceholderStr
}

func (dt *DateFilterConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableDateFilter, dt)
}
