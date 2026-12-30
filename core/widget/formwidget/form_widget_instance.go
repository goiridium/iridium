package formwidget

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type FormWidgetInstance struct {
	*widget.WidgetConcrete
	Form *form.FormConcrete
}

func (rw *FormWidgetInstance) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.FormWidget, rw)
}
