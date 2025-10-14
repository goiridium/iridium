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
	action2 "github.com/iridiumgo/iridium/network/core/action"
	networkForm "github.com/iridiumgo/iridium/network/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormPage[T any] struct {
	page2.PanelPageResolvable
	Form form.FormResolvable[T]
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

// // TODO - These actions should be resolved a different way. Via bootstrap probably!
// func (fp *FormPage[T]) ResolveActions(w http.ResponseWriter, r *http.Request) []action.IActionConcrete {
//	var actions []action.IActionConcrete
//	for _, a := range fp.ActionsArr {
//		actions = append(actions, a.Resolve(w, r))
//	}
//	return actions
// }

// func (fp *FormPage[T]) Resolve(ctx iridiumContext.Context) []templ.Component {
//
// }

func (fp *FormPage[T]) GetHeaderActions() []actions.IActionResolvable[*iridiumContext.PanelPageContext] {
	return fp.HeaderActionsArr
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	action2.RegisterActionRoutes(mux, fp.HeaderActionsArr)
	networkForm.RegisterRoutes[T](&fp.Form, mux)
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
