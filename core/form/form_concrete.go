package form

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/tree"
	"github.com/asosick/iridium/network/helpers"
	"github.com/asosick/iridium/view/layout/form"
	"net/http"
	"net/url"
)

type ConcreteForm[T any] struct {
	Form           tree.FormTree[T]
	Route          string
	LiveRoute      string
	ActionRoute    string
	ActionCallback func(ctx context.FormSubmitContext[T], data url.Values)
	DataCallback   func(ctx context.FormSubmitContext[T]) url.Values
}

func NewConcreteForm[T any](name string, fields ...field.ResolvableFormField[context.FieldContext[T]]) *ConcreteForm[T] {
	for _, f := range fields {
		f.ISetFormRoute(name)
	}
	return &ConcreteForm[T]{
		Form:        tree.NewTreeForm[T](fields...),
		Route:       name,
		LiveRoute:   name + "/live",
		ActionRoute: name + "/action",
		ActionCallback: func(ctx context.FormSubmitContext[T], data url.Values) {

		},
		DataCallback: func(ctx context.FormSubmitContext[T]) url.Values {
			return make(url.Values)
		},
	}
}

func (cf *ConcreteForm[T]) RunRoute() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Context: context.NewContext(r, w),
		}
		data := cf.DataCallback(ctx)
		fields := cf.Form.ResolveWithoutValidation(ctx.Model, w, ctx.Request, data)
		concreteForm := form.NewConcreteForm[T](fields, cf.ActionRoute)
		concreteForm.Component().Render(ctx.Request.Context(), ctx.Writer)
	}
}

func (fp *ConcreteForm[T]) RunLiveCallback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Context: context.NewContext(r, w),
		}
		data, err := helpers.GetFormData(r)
		if err != nil {
			http.Error(w, "Could not get form data", 500)
			return
		}
		fields := fp.Form.Resolve(ctx.Model, w, ctx.Request, data.Values)
		concreteForm := form.NewConcreteForm[T](fields, fp.ActionRoute)
		concreteForm.Component().Render(ctx.Request.Context(), ctx.Writer)
	}
}

func (fp *ConcreteForm[T]) RunActionCallback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := helpers.GetFormData(r)
		if err != nil {
			http.Error(w, "Could not get form data", 500)
			return
		}
		f, err := helpers.BindFormToStruct[T](data)
		if err != nil {
			http.Error(w, "Could not bind form data to struct", 500)
			return
		}
		fmt.Println(f)
		ctx := context.FormSubmitContext[T]{
			Context: context.NewContext(r, w),
			Model:   f,
			Form:    f,
		}
		fields, passed := fp.Form.ResolveAndValidate(ctx.Model, w, ctx.Request, data.Values)
		if !passed {
			concreteForm := form.NewConcreteForm[T](fields, fp.ActionRoute)
			concreteForm.Component().Render(ctx.Request.Context(), ctx.Writer)
			return
		}
		fp.ActionCallback(ctx, data.Values)
	}
}

// Ill need some way to get the base component without injecting context. I dunno if this is possible. I mean it is, but how?
func (fp *ConcreteForm[T]) Component(writer http.ResponseWriter, req *http.Request) templ.Component {
	ctx := context.FormSubmitContext[T]{
		Context: context.NewContext(req, writer),
	}
	data := fp.DataCallback(ctx)
	fields := fp.Form.ResolveWithoutValidation(ctx.Model, ctx.Writer, ctx.Request, data)
	concreteForm := form.NewConcreteForm[T](fields, fp.ActionRoute)
	return concreteForm.Component()
}

func (fp *ConcreteForm[T]) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc(fp.Route, fp.RunRoute())
	mux.HandleFunc(fp.LiveRoute, fp.RunLiveCallback())
	mux.HandleFunc(fp.ActionRoute, fp.RunActionCallback())
}
