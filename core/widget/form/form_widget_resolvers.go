package form

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormWidgetResolvable[M core.Model] struct {
	widget.WidgetResolvable[*ctxWidget.Widget]
	Form *form.FormResolvable[M]
}

func NewResolvableFormWidget[M core.Model](slug string, definition *form.FormDefinitionResolvable[M]) *FormWidgetResolvable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &FormWidgetResolvable[M]{
		WidgetResolvable: *widget.NewResolvableWidget[*ctxWidget.Widget](slug),
		Form:             form.NewResolvableForm(slug, definition),
	}
}

func (rw *FormWidgetResolvable[M]) Resolve(ctx *ctxWidget.Widget) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*FormWidgetResolvable[M], *FormWidgetInstance, *ctxWidget.Widget](
		ctx, resolvers.FormWidgetResolver, rw,
	)
}

func (rw *FormWidgetResolvable[M]) ResolveViaRequest(r *http.Request, w http.ResponseWriter) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*FormWidgetResolvable[M], *FormWidgetInstance, *ctxWidget.Widget](
		w, r, resolvers.FormWidgetResolver, rw,
	)
}

func (rw *FormWidgetResolvable[M]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithRequest[*FormWidgetResolvable[M], *FormWidgetInstance, *ctxWidget.Widget](
		w, r, resolvers.FormWidgetResolver, views.FormWidget, rw,
	)
}

func (rw *FormWidgetResolvable[M]) RegisterRoutes(mux wrapper.IMux) {
	form.RegisterRoutes[M](rw.Form, mux)
}

// SetSlug keeps the widget slug and the underlying form's route slugs in sync
// so the registered routes and the rendered client URLs match.
func (rw *FormWidgetResolvable[M]) SetSlug(slug string) {
	rw.WidgetResolvable.Slug = slug
	rw.Form.SetSlug(slug)
}
