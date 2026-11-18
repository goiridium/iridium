package tablewidget

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
)

// TableWidgetInstance is a resolved table widget, the same for every model.
type TableWidgetInstance struct {
	*widget.WidgetConcrete
	Table *table.TableInstance
}

func (rw *TableWidgetInstance) Component() templ.Component {
	return registry.MustResolveTypedView(views.TableWidget, rw)
}
