package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
)

type PanelFormPage[T any] struct {
	*FormPage[T]
	panelPage *PanelPageResolvable
}

func NewPanelFormPage[T any](name string, slug string, f *form.FormDefinition[T]) *PanelFormPage[T] {
	return &PanelFormPage[T]{
		FormPage:  NewFormPage[T](name, slug, f),
		panelPage: NewPanelPage(name, slug),
	}
}

func (pfp *PanelFormPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	formPageContent, _ := pfp.FormPage.GetComponent(w, r)

	return bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
		PanelPageConcrete: *pfp.panelPage.Resolve(context.NewPanelPageContext(r, w)),
		BasePageInstance: page.BasePageInstance{
			Name:    pfp.Name,
			Slug:    pfp.Slug,
			Content: formPageContent,
		},
	}), nil
}

//func (pfp *PanelFormPage[T]) Resolve(ctx *context.PanelPageContext) *PanelPageInstance {
//	return bootstrap.MustResolveConcreteWithContext[*PanelFormPage[T], *PanelPageInstance, *context.PanelPageContext](
//		ctx, resolvers.FormPanelPageResolver, pfp,
//	)
//}
//
