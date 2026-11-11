package table

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/widget"
)

// TableWidgetInstance is a resolved table widget, the same for every model.
type TableWidgetInstance struct {
	*widget.WidgetConcrete
	Table *table.TableInstance
}

func (rw *TableWidgetInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableWidget, rw)
}
