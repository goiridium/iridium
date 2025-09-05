package table

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
)

type TableWidgetInstance struct {
	ConcreteWidget widget.WidgetConcrete
	Table          table.TableInstance
}

func (rw *TableWidgetInstance) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[TableWidgetInstance](views.TableWidget, rw))
}
