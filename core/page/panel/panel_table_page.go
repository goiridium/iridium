package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	new2 "github.com/iridiumgo/iridium/core/page"
	table2 "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type PanelTablePage[T any] struct {
	*PanelPageResolvable
	*TablePage[T]
}

func NewPanelTablePage[T any](name string, slug string, t *table2.TableResolvable[T]) *PanelTablePage[T] {
	ptp := &PanelTablePage[T]{
		TablePage:           NewTablePage[T](name, slug, t),
		PanelPageResolvable: NewPanelPage(name, slug),
	}
	ptp.PanelPageResolvable.Carrier.PrefixedSubActionable(slug, t.Actionable)
	return ptp
}

//func (ptp *PanelTablePage[T]) Resolve(ctx *context.PanelPageContext) *PanelPageInstance {
//	return bootstrap.MustResolveConcreteWithContext[*PanelTablePage[T], *PanelPageInstance, *context.PanelPageContext](
//		ctx, resolvers.TablePanelPageResolver, ptp,
//	)
//}

func (ptp *PanelTablePage[T]) RegisterRoutes(mux wrapper.IMux) {
	ptp.TablePage.RegisterRoutes(mux)
	ptp.PanelPageResolvable.RegisterRoutes(mux)
}

func (pfp *PanelTablePage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	formPageContent, _ := pfp.TablePage.GetComponent(w, r)

	return bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
		PanelPageConcrete: *pfp.PanelPageResolvable.Resolve(context.NewPanelPageContext(r, w)),
		BasePageInstance: new2.BasePageInstance{
			Name:    pfp.TablePage.Name,
			Slug:    pfp.TablePage.BasePage.Slug,
			Content: formPageContent,
		},
	}), nil
}
