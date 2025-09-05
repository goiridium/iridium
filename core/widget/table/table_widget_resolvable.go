package table

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/utils"
)

type TableWidgetResolvable[M any] struct {
	widget.WidgetResolvable
	Table table.TableResolvable[M]
}

func NewResolvableTableWidget[M any](slug string) *TableWidgetResolvable[M] {
	return &TableWidgetResolvable[M]{
		WidgetResolvable: *widget.NewResolvableWidget(slug),
		Table:            *table.NewTable[M](slug),
	}
}

func (rw *TableWidgetResolvable[M]) Resolve(ctx *context.WidgetContext) *widget.WidgetConcrete {
	return &widget.WidgetConcrete{
		Slug:     rw.Slug,
		Name:     rw.GetName(ctx),
		LazyLoad: rw.IsLazyLoad(ctx),
		Hidden:   rw.IsHidden(ctx),
	}
}

func (rw *TableWidgetResolvable[M]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	comp, err := bootstrap.ResolveToComponent(w, r, resolvers.TableWidgetResolver, views.TableWidget, rw)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return utils.RenderingError()
	}
	return comp
}

func (rw *TableWidgetResolvable[M]) RegisterRoutes(mux wrapper.IMux) {

}
