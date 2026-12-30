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
// failure is reported) and renders the inline rendering error. On a page it
// keeps the widget's place there, its label and its columns.
type unavailableWidget struct {
	*WidgetConcrete
	place *pageWidget
}

func (u *unavailableWidget) Component() templ.Component {
	if u.place == nil {
		return utils.RenderingError()
	}
	return u.place.frame(utils.RenderingErrorCard(u.LabelStr))
}

// OrUnavailable returns resolved, or a widget that renders the inline rendering
// error when there is none: resolved is nil, or a nil pointer, as a resolver
// leaves it when a callback failed. It is for a widget type of an app's own
// that renders itself, in a route of its own or in its Component(w, r); a page
// does the same for the widgets it lists.
func OrUnavailable(resolved IWidgetConcrete, slug string) IWidgetConcrete {
	if isNil(resolved) {
		return &unavailableWidget{WidgetConcrete: NewWidgetConcrete(slug)}
	}
	return resolved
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
