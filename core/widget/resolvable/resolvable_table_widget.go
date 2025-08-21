package resolvable

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/widget/concrete"
)

type TableWidgetInstance[M any] struct {
	ConcreteWidget concrete.ConcreteWidget
	Table          table.InstanceTable[M]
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
