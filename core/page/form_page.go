package page

import (
	"iridium/core/action"
	"iridium/core/context"
	"iridium/core/form/tree"
	"iridium/view/layout/form"
	"iridium/view/page"
	"net/http"
)

type FormPage[T any] struct {
	BasePage
	Form           tree.FormTree[T]
	Actions        []*action.ConcreteAction[T]
	Route          string
	LiveRoute      string
	ActionRoute    string
	ActionCallback func(ctx context.FormSubmitContext[T], data map[string]string)
}

func (fp *FormPage[T]) RunRoute() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Request: r,
			Writer:  w,
		}
		data := GetParams(w, r)
		fields := fp.Form.Resolve(ctx.Model, ctx.Request, data)
		concreteForm := form.NewConcreteForm[T](fields, fp.ActionRoute)
		p := page.CrudContentPage[T](fp.Name, "", fp.Actions, concreteForm.Component())
		p.Render(ctx.Request.Context(), ctx.Writer)
	}
}

func (fp *FormPage[T]) RunLiveCallback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Request: r,
			Writer:  w,
		}
		data := GetParams(w, r)
		fields := fp.Form.Resolve(ctx.Model, ctx.Request, data)
		concreteForm := form.NewConcreteForm[T](fields, fp.ActionRoute)
		p := page.CrudContentPage[T](fp.Name, "", fp.Actions, concreteForm.Component())
		p.Render(ctx.Request.Context(), ctx.Writer)
	}
}

func (fp *FormPage[T]) RunActionCallback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Request: r,
			Writer:  w,
		}
		data := GetParams(w, r)
		fp.ActionCallback(ctx, data)
	}
}

func (fp *FormPage[T]) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc(fp.Route, fp.RunRoute())
	mux.HandleFunc(fp.LiveRoute, fp.RunLiveCallback())
	mux.HandleFunc(fp.ActionRoute, fp.RunActionCallback())
}

func GetParams(w http.ResponseWriter, r *http.Request) map[string]string {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return make(map[string]string)
	}

	// Convert to map[string]string (take only first value)
	paramMap := make(map[string]string)
	for key, values := range r.PostForm {
		if len(values) > 0 {
			paramMap[key] = values[0]
		}
	}
	return paramMap
}
