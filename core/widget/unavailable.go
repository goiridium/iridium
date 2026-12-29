package widget

import (
	"errors"
	"reflect"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/view/utils"
)

// unavailableWidget stands in for a widget that failed for this request (the
// failure is reported). It keeps the widget's place on the page, its label
// and its columns, and renders the inline rendering error.
type unavailableWidget struct {
	*WidgetConcrete
	place *pageWidget
}

func (u *unavailableWidget) Component() templ.Component {
	return u.place.frame(utils.RenderingErrorCard(u.LabelStr))
}

var errUnavailable = errors.New("the widget is unavailable")

// unavailable stands in for the widget, as far as it was resolved: concrete is
// nil when its resolver gave nothing.
func (p *pageWidget) unavailable(concrete IWidgetConcrete) IWidgetConcrete {
	placeholder := NewWidgetConcrete(p.widget.GetSlug())
	if !isNil(concrete) {
		placeholder.ColumnSpanMap = concrete.GetColumnSpan()
		if labelled, ok := concrete.(interface{ GetLabel() string }); ok {
			placeholder.LabelStr = labelled.GetLabel()
		}
	} else if settings, ok := p.widget.(interface {
		GetLabel(ctx *ctxwidget.Widget) string
		GetColumnSpan(ctx *ctxwidget.Widget) map[string]int
	}); ok {
		// Only what is set once: with its request failed, no callback runs.
		callbackerr.FailPart(p.request.Context(), errUnavailable)
		ctx := ctxwidget.NewWidgetContext(p.request, nil)
		placeholder.LabelStr = settings.GetLabel(ctx)
		placeholder.ColumnSpanMap = settings.GetColumnSpan(ctx)
	}
	return &unavailableWidget{WidgetConcrete: placeholder, place: p}
}

// isNil reports whether resolved is nil, or a nil pointer in the interface,
// as a failed resolver leaves it.
func isNil(resolved IWidgetConcrete) bool {
	if resolved == nil {
		return true
	}
	v := reflect.ValueOf(resolved)
	return v.Kind() == reflect.Pointer && v.IsNil()
}
