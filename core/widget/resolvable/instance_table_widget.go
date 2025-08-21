package resolvable

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget/concrete"
)

type TableWidgetInstance struct {
	ConcreteWidget concrete.ConcreteWidget
	Table          table.InstanceTable
}

func (rw *TableWidgetInstance) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[TableWidgetInstance](bootstrap.TableWidget, rw))
}
