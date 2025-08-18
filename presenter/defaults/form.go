package defaults

import (
	"fmt"
	"github.com/a-h/templ"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/network/helpers"
	"github.com/asosick/iridium/presenter"
	tableView "github.com/asosick/iridium/view/components/table"
	formView "github.com/asosick/iridium/view/layout/form"
	"net/http"
)

const (
	FormResolver       = "table::resolver:list"
	FormResolverLive   = "table::resolver:live"
	FormResolverAction = "table::resolver:action"
	FormViewBase       = "table::view:base"
)

type ConcreteForm[T any] = formView.ConcreteForm[T]

func RegisterFormResolvers[T any]() {
	presenter.RegisterNamedResolver[form.ConcreteForm[T]](FormResolver,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (presenter.Resolvable, error) {
			return presenter.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				ctx := iridiumContext.FormSubmitContext[T]{
					Context: iridiumContext.NewContext(r, w),
				}
				data := v.DataCallback(ctx)
				fields := v.Form.ResolveWithoutValidation(ctx.Model, w, ctx.Request, data)
				concreteForm := formView.NewConcreteForm[T](fields, v.ActionRoute)
				component := concreteForm.Component()
				return component, nil
			}), nil
		})
	presenter.RegisterNamedResolver[form.ConcreteForm[T]](FormResolver,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (presenter.Resolvable, error) {
			return presenter.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				ctx := iridiumContext.FormSubmitContext[T]{
					Context: iridiumContext.NewContext(r, w),
				}
				data, err := helpers.GetFormData(r)
				if err != nil {
					return nil, err
				}
				fields := v.Form.ResolveWithoutValidation(ctx.Model, w, ctx.Request, data.Values)
				concreteForm := formView.NewConcreteForm[T](fields, v.ActionRoute)
				component := concreteForm.Component()
				return component, nil
			}), nil
		})
	presenter.RegisterNamedResolver[form.ConcreteForm[T]](FormResolver,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (presenter.Resolvable, error) {
			return presenter.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				data, err := helpers.GetFormData(r)
				if err != nil {
					http.Error(w, "Could not get form data", 500)
					return nil, err
				}
				f, err := helpers.BindFormToStruct[T](data)
				if err != nil {
					http.Error(w, "Could not bind form data to struct", 500)
					return nil, err
				}
				fmt.Println(f)
				ctx := iridiumContext.FormSubmitContext[T]{
					Context: iridiumContext.NewContext(r, w),
					Model:   f,
					Form:    f,
				}
				fields, passed := v.Form.ResolveAndValidate(ctx.Model, w, ctx.Request, data.Values)
				if !passed {
					concreteForm := formView.NewConcreteForm[T](fields, v.ActionRoute)
					return concreteForm.Component(), nil
				}
				v.ActionCallback(ctx, data.Values)
				return templ.NopComponent, nil
			}), nil
		})
}

func RegisterFormViews[T any]() {
	presenter.RegisterNamedView(FormViewBase, func(v table.ConcreteTable[T]) (templ.Component, error) {
		return formView.NewConcreteForm[T](fields, v..).Component(), nil
	})
}
