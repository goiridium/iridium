package defaults

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/network/helpers"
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
	bootstrap.RegisterNamedResolver[form.ConcreteForm[T]](FormResolver,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				ctx := iridiumContext.FormSubmitContext[T]{
					Context:   iridiumContext.NewContext(r, w),
					Operation: v.Operation,
				}
				data := v.DataCallback(ctx)
				fmt.Println(data)
				model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
				if err != nil {
					return nil, err
				}
				fields := v.Form.ResolveWithoutValidation(*model, w, ctx.Request, data, v.Operation)
				var submitRoute string
				submitRoute, err = v.ResolveSlug(r)
				if err != nil {
					return nil, err
				}

				submitVisible := v.Operation != enum.FormOperationView

				return form.FormInstance[T]{
					ConcreteForm:  &v,
					Fields:        fields,
					SubmitRoute:   submitRoute,
					SubmitVisible: submitVisible,
				}, nil
			}), nil
		})
	bootstrap.RegisterNamedResolver[form.ConcreteForm[T]](FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				data, err := helpers.GetFormData(r)
				if err != nil {
					return nil, err
				}
				model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
				if err != nil {
					return nil, err
				}
				fields := v.Form.ResolveWithoutValidation(*model, w, r, data.Values, v.Operation)
				var submitRoute string
				submitRoute, err = v.ResolveSlug(r)
				if err != nil {
					return nil, err
				}
				submitVisible := v.Operation != enum.FormOperationView

				return form.FormInstance[T]{
					ConcreteForm:  &v,
					Fields:        fields,
					SubmitRoute:   submitRoute,
					SubmitVisible: submitVisible,
				}, nil
			}), nil
		})
	bootstrap.RegisterNamedResolver[form.ConcreteForm[T]](FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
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
				model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
				if err != nil {
					return nil, err
				}
				fields, passed := v.Form.ResolveAndValidate(*model, w, r, data.Values, v.Operation)
				var submitRoute string
				submitRoute, err = v.ResolveSlug(r)
				if err != nil {
					return nil, err
				}
				if !passed {
					submitVisible := v.Operation != enum.FormOperationView
					return form.FormInstance[T]{
						ConcreteForm:  &v,
						Fields:        fields,
						SubmitRoute:   submitRoute,
						SubmitVisible: submitVisible,
					}, nil
				}

				ctx := iridiumContext.FormSubmitContext[T]{
					Context:   iridiumContext.NewContext(r, w),
					Operation: v.Operation,
					Model:     f,
					Form:      f,
				}
				v.ActionCallback(ctx, data.Values)
				return templ.NopComponent, nil
			}), nil
		})
}

func RegisterFormViews[T any]() {
	bootstrap.RegisterNamedView(FormViewBase, func(v form.FormInstance[T]) (templ.Component, error) {
		concreteForm := formView.NewConcreteForm[T](v.Fields, v.SubmitRoute, v.SubmitVisible)
		return concreteForm.Component(), nil
	})
}
