package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/widget"
)

type TableWidgetInstance[T core.Model] struct {
	ConcreteWidget widget.WidgetConcrete
	Table          table.TableInstance[T]
}

func (rw *TableWidgetInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableWidget, rw)
}
