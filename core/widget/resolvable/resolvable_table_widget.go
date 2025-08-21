package resolvable

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget/concrete"
	"github.com/asosick/iridium/network/wrapper"
)

type TableWidgetInstance[M any] struct {
	ConcreteWidget concrete.ConcreteWidget
	Table          table.InstanceTable
}

type ResolvableTableWidget[M any] struct {
	ResolvableWidget
	Table table.ResolvableTable[M]
}

func NewResolvableTableWidget[M any](slug string) *ResolvableTableWidget[M] {
	return &ResolvableTableWidget[M]{
		ResolvableWidget: *NewResolvableWidget(slug),
		Table:            *table.NewTable[M](slug),
	}
}

func (rw *ResolvableTableWidget[M]) Resolve(ctx *context.WidgetContext) *concrete.ConcreteWidget {
	return &concrete.ConcreteWidget{
		Slug:     rw.slug,
		Name:     rw.GetName(ctx),
		LazyLoad: rw.IsLazyLoad(ctx),
		Hidden:   rw.IsHidden(ctx),
	}
}

func (rw *TableWidgetInstance[M]) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[TableWidgetInstance[M]](bootstrap.TableWidget, rw))
}

func (rw *ResolvableTableWidget[M]) RegisterRoutes(mux wrapper.Mux) {

}
