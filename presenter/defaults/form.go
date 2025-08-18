package defaults

import (
	"fmt"
	"github.com/a-h/templ"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/network/helpers"
	"github.com/asosick/iridium/presenter"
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
				fmt.Println("Whatever")
				model, err := driver.GetModelFromRequest(r, &drivers.GormDriver[T]{})
				if err != nil {
					return nil, err
				}
				fields := v.Form.ResolveWithoutValidation(*model, w, ctx.Request, data)
				return form.FormInstance[T]{
					ConcreteForm: &v,
					Fields:       fields,
				}, nil
			}), nil
		})
	presenter.RegisterNamedResolver[form.ConcreteForm[T]](FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (presenter.Resolvable, error) {
			return presenter.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				data, err := helpers.GetFormData(r)
				fmt.Println("Whatever")
				if err != nil {
					return nil, err
				}
				model, err := driver.GetModelFromRequest(r, &drivers.GormDriver[T]{})
				if err != nil {
					return nil, err
				}
				fields := v.Form.ResolveWithoutValidation(*model, w, r, data.Values)
				return form.FormInstance[T]{
					ConcreteForm: &v,
					Fields:       fields,
				}, nil
			}), nil
		})
	presenter.RegisterNamedResolver[form.ConcreteForm[T]](FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (presenter.Resolvable, error) {
			return presenter.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				data, err := helpers.GetFormData(r)
				fmt.Println("Whatever")

				if err != nil {
					http.Error(w, "Could not get form data", 500)
					return nil, err
				}
				f, err := helpers.BindFormToStruct[T](data)
				if err != nil {
					http.Error(w, "Could not bind form data to struct", 500)
					return nil, err
				}
				model, err := driver.GetModelFromRequest(r, &drivers.GormDriver[T]{})
				if err != nil {
					return nil, err
				}
				fields, passed := v.Form.ResolveAndValidate(*model, w, r, data.Values)
				if !passed {
					return form.FormInstance[T]{
						ConcreteForm: &v,
						Fields:       fields,
					}, nil
				}

				ctx := iridiumContext.FormSubmitContext[T]{
					Context: iridiumContext.NewContext(r, w),
					Model:   f,
					Form:    f,
				}
				v.ActionCallback(ctx, data.Values)
				return templ.NopComponent, nil
			}), nil
		})
}

func RegisterFormViews[T any]() {
	presenter.RegisterNamedView(FormViewBase, func(v form.FormInstance[T]) (templ.Component, error) {
		concreteForm := formView.NewConcreteForm[T](v.Fields, v.ConcreteForm.ActionRoute)
		return concreteForm.Component(), nil
	})
}
