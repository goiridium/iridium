package page

import (
	"iridium/core/action"
	"iridium/core/context"
	"iridium/core/driver"
	"iridium/core/form/tree"
	"iridium/network/helpers"
	"iridium/view/layout/form"
	"iridium/view/page"
	"net/http"
)

type FormPage[T any] struct {
	BasePage
	Form           tree.FormTree[T]
	Actions        []action.ResolvableAction[T]
	Route          string
	LiveRoute      string
	ActionRoute    string
	ActionCallback func(ctx context.FormSubmitContext[T], data map[string]string)
	DataCallback   func(ctx context.FormSubmitContext[T]) map[string]string
	Driver         driver.Driver[T]
}

func (fp *FormPage[T]) ResolveActions(w http.ResponseWriter, r *http.Request) []action.ConcreteAction[T] {
	ctx := &context.RecordActionContext[T]{
		ActionContext: context.ActionContext{
			Request: r,
			Writer:  w,
		},
	}
	var actions []action.ConcreteAction[T]
	for _, a := range fp.Actions {
		actions = append(actions, *a.Resolve(ctx))
	}
	return actions
}

func (fp *FormPage[T]) RunRoute() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Request: r,
			Writer:  w,
		}
		data := fp.DataCallback(ctx)
		fields := fp.Form.Resolve(ctx.Model, ctx.Request, data)
		concreteForm := form.NewConcreteForm[T](fields, fp.ActionRoute)
		p := page.CrudContentPage[T](fp.Name, "", fp.ResolveActions(w, r), concreteForm.Component())
		p.Render(ctx.Request.Context(), ctx.Writer)
	}
}

func (fp *FormPage[T]) RunLiveCallback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Request: r,
			Writer:  w,
		}
		data := fp.DataCallback(ctx)
		fields := fp.Form.Resolve(ctx.Model, ctx.Request, data)
		concreteForm := form.NewConcreteForm[T](fields, fp.ActionRoute)
		p := page.CrudContentPage[T](fp.Name, "", fp.ResolveActions(w, r), concreteForm.Component())
		p.Render(ctx.Request.Context(), ctx.Writer)
	}
}

func (fp *FormPage[T]) RunActionCallback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Request: r,
			Writer:  w,
		}
		data := helpers.GetFormParams(ctx.Writer, ctx.Request)
		fields, passed := fp.Form.ResolveAndValidate(ctx.Model, ctx.Request, data)
		if !passed {
			concreteForm := form.NewConcreteForm[T](fields, fp.ActionRoute)
			p := page.CrudContentPage[T](fp.Name, "", fp.ResolveActions(w, r), concreteForm.Component())
			p.Render(ctx.Request.Context(), ctx.Writer)
			return
		}
		fp.ActionCallback(ctx, data)
	}
}

func (fp *FormPage[T]) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc(fp.Route, fp.RunRoute())
	mux.HandleFunc(fp.LiveRoute, fp.RunLiveCallback())
	mux.HandleFunc(fp.ActionRoute, fp.RunActionCallback())
}
