package form

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/widget"
)

type FormWidgetInstance struct {
	*widget.WidgetConcrete
	Form *form.FormConcrete
}

func (rw *FormWidgetInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableWidget, rw)
}
