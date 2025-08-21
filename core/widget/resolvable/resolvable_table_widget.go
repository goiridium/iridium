package resolvable

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/widget/concrete"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/utils"
	"net/http"
)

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

func (rw *ResolvableTableWidget[M]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.TableWidgetResolver, bootstrap.TableWidget, rw)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return utils.RenderingError()
	}
	return comp
}

func (rw *ResolvableTableWidget[M]) RegisterRoutes(mux wrapper.Mux) {

}
