package form

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/network/helpers"
	"github.com/asosick/iridium/network/wrapper"
	formView "github.com/asosick/iridium/view/layout/form"
	"net/http"
)

func RunRoute[T any](cf *form.ConcreteForm[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Context: context.NewContext(r, w),
		}
		data := cf.DataCallback(ctx)
		fields := cf.Form.ResolveWithoutValidation(ctx.Model, w, ctx.Request, data)
		concreteForm := formView.NewConcreteForm[T](fields, cf.ActionRoute)
		concreteForm.Component().Render(ctx.Request.Context(), ctx.Writer)
	}
}

func RunLiveCallback[T any](fp *form.ConcreteForm[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.FormSubmitContext[T]{
			Context: context.NewContext(r, w),
		}
		data, err := helpers.GetFormData(r)
		if err != nil {
			http.Error(w, "Could not get form data", 500)
			return
		}
		fields := fp.Form.ResolveWithoutValidation(ctx.Model, w, ctx.Request, data.Values)
		concreteForm := formView.NewConcreteForm[T](fields, fp.ActionRoute)
		concreteForm.Component().Render(ctx.Request.Context(), ctx.Writer)
	}
}

func RunActionCallback[T any](fp *form.ConcreteForm[T]) http.HandlerFunc {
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
			concreteForm := formView.NewConcreteForm[T](fields, fp.ActionRoute)
			concreteForm.Component().Render(ctx.Request.Context(), ctx.Writer)
			return
		}
		fp.ActionCallback(ctx, data.Values)
	}
}

func Component[T any](fp *form.ConcreteForm[T], writer http.ResponseWriter, req *http.Request) templ.Component {
	ctx := context.FormSubmitContext[T]{
		Context: context.NewContext(req, writer),
	}
	data := fp.DataCallback(ctx)
	fields := fp.Form.ResolveWithoutValidation(ctx.Model, ctx.Writer, ctx.Request, data)
	concreteForm := formView.NewConcreteForm[T](fields, fp.ActionRoute)
	return concreteForm.Component()
}

func RegisterRoutes[T any](fp *form.ConcreteForm[T], mux *wrapper.PanelMux) {
	mux.Register(fp.Route, RunRoute(fp))
	mux.Register(fp.LiveRoute, RunLiveCallback(fp))
	mux.Register(fp.ActionRoute, RunActionCallback(fp))
}
