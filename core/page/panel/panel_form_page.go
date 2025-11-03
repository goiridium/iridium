package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type PanelFormPage[T any] struct {
	*FormPage[T]
	*PanelPageResolvable
}

func NewPanelFormPage[T any](name string, slug string, f *form.FormDefinition[T]) *PanelFormPage[T] {
	return &PanelFormPage[T]{
		FormPage:            NewFormPage[T](name, slug, f),
		PanelPageResolvable: NewPanelPage(name, slug),
	}
}

func (ptp *PanelFormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	ptp.FormPage.RegisterRoutes(mux)
	ptp.PanelPageResolvable.RegisterRoutes(mux)
}

func (pfp *PanelFormPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	formPageContent, _ := pfp.FormPage.GetComponent(w, r)

	return bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
		PanelPageConcrete: *pfp.PanelPageResolvable.Resolve(context.NewPanelPageContext(r, w)),
		BasePageInstance: page.BasePageInstance{
			Name:    pfp.Name,
			Slug:    pfp.Slug,
			Content: formPageContent,
		},
	}), nil
}

// Form Page Setters

func (ptp *PanelFormPage[T]) SlugResolver(resolver form.SlugResolverConfig) *PanelFormPage[T] {
	ptp.FormPage.Form.SlugResolver(resolver)
	return ptp
}

//func (pfp *PanelFormPage[T]) Resolve(ctx *context.PanelPageContext) *PanelPageInstance {
//	return bootstrap.MustResolveConcreteWithContext[*PanelFormPage[T], *PanelPageInstance, *context.PanelPageContext](
//		ctx, resolvers.FormPanelPageResolver, pfp,
//	)
//}
//
