package form

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/widget"
)

type FormWidgetInstance struct {
	*widget.WidgetConcrete
	Form *form.FormConcrete
}

func (rw *FormWidgetInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormWidget, rw)
}
