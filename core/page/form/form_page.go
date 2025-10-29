package form

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	page2 "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/core/widget"
	networkForm "github.com/iridiumgo/iridium/network/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormPage[T any] struct {
	page2.PanelPageResolvable
	Form form.FormResolvable[T]
}

func NewFormPage[T any](name string, slug string, form form.FormResolvable[T]) *FormPage[T] {
	fp := &FormPage[T]{
		PanelPageResolvable: *page2.NewPanelPageResolvable(name, slug),
		Form:                form,
	}
	// Attach form's actions to page's actionable to get the appropriate prefix.
	fp.PanelPageResolvable.Carrier.PrefixedSubActionable(name, form.FormDefinition.Actionable)
	return fp
}

func (fp *FormPage[T]) HeaderWidgets(widgets ...widget.IWidgetResolvable) *FormPage[T] {
	fp.HeaderWidgetsArr = widgets
	return fp
}

func (fp *FormPage[T]) HeaderActions(actions ...actions.IActionResolvable[*iridiumContext.PanelPageContext]) *FormPage[T] {
	for _, a := range actions {
		a.ISetSlug(fp.Slug + "/action/" + a.GetSlug())
	}

	fp.HeaderActionsArr = actions
	return fp
}

func (fp *FormPage[T]) GetHeaderActions() []actions.IActionResolvable[*iridiumContext.PanelPageContext] {
	return fp.HeaderActionsArr
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	// action2.RegisterActionRoutes(mux, fp.HeaderActionsArr)
	networkForm.RegisterRoutes[T](&fp.Form, mux)
	// Register any stored actions
	//fp.Carrier.Execute(mux)
	mux.HandleFunc(
		fp.Slug, func(w http.ResponseWriter, r *http.Request) {
			comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormPage[T], *FormPageInstance, *iridiumContext.PanelPageContext](
				w, r, resolvers.FormPageResolver, views.PagePanelForm, fp,
			)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, "Could not view page", 500)
				return
			}
			err = comp.Render(r.Context(), w)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, "Could not view page", 500)
				return
			}
		},
	)
}

// Setters
func (fp *FormPage[T]) Title(title string) *FormPage[T] {
	util.SetFieldValue(&fp.TitleStr, title)
	return fp
}

func (fp *FormPage[T]) TitleFn(fn func(ctx *iridiumContext.PanelPageContext) string) *FormPage[T] {
	util.SetFieldValue(&fp.TitleStr, fn)
	return fp
}

func (fp *FormPage[T]) Description(description string) *FormPage[T] {
	util.SetFieldValue(&fp.DescriptionStr, description)
	return fp
}

func (p *FormPage[T]) SubNavigable() *FormPage[T] {
	p.Navigable.NavGroupVisible = true
	return p
}

func (p *FormPage[T]) Icon(icon *icon.Icon) *FormPage[T] {
	p.Navigable.NavIcon = icon
	return p
}
