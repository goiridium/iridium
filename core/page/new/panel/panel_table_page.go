package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	new2 "github.com/iridiumgo/iridium/core/page/new"
	"github.com/iridiumgo/iridium/core/page/new/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type PanelTablePage[T any] struct {
	panelPage PanelPageResolvable
	table.TablePage[T]
}

//func (ptp *PanelTablePage[T]) Resolve(ctx *context.PanelPageContext) *PanelPageInstance {
//	return bootstrap.MustResolveConcreteWithContext[*PanelTablePage[T], *PanelPageInstance, *context.PanelPageContext](
//		ctx, resolvers.TablePanelPageResolver, ptp,
//	)
//}

func (ptp *PanelTablePage[T]) RegisterRoutes(mux wrapper.IMux) {
	ptp.panelPage.RegisterRoutes(mux)
}

func (pfp *PanelTablePage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	formPageContent, _ := pfp.TablePage.GetComponent(w, r)

	return bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
		PanelPageConcrete: *pfp.panelPage.Resolve(context.NewPanelPageContext(r, w)),
		BasePageInstance: new2.BasePageInstance{
			Name:    pfp.TablePage.Name,
			Slug:    pfp.TablePage.BasePage.Slug,
			Content: formPageContent,
		},
	}), nil
}
