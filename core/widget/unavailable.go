package widget

import (
	"reflect"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/view/utils"
)

// unavailableWidget stands in for a widget whose content could not be resolved
// for this request (its resolver failed and the failure was logged). It keeps
// the widget's slot and renders the inline rendering error, as a failed table
// does, instead of leaving a nil widget for the page to call.
type unavailableWidget struct {
	*WidgetConcrete
}

func (u *unavailableWidget) Component() templ.Component {
	return utils.RenderingError()
}

// OrUnavailable returns resolved, or a placeholder rendering the inline error
// when resolved is nil (including a typed nil from a failed resolver).
func OrUnavailable(resolved IWidgetConcrete, slug string) IWidgetConcrete {
	if resolved == nil {
		return &unavailableWidget{WidgetConcrete: NewWidgetConcrete(slug)}
	}
	if v := reflect.ValueOf(resolved); v.Kind() == reflect.Pointer && v.IsNil() {
		return &unavailableWidget{WidgetConcrete: NewWidgetConcrete(slug)}
	}
	return resolved
}
