package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/widget"
)

// TableWidgetInstance is a resolved table widget, the same for every model.
type TableWidgetInstance struct {
	*widget.WidgetConcrete
	Table *table.TableInstance
}

func (rw *TableWidgetInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableWidget, rw)
}
