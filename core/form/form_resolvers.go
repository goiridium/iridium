package form

import (
	"fmt"
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/network/helpers"
)

func RegisterFormResolver[T any]() {
	bootstrap.RegisterContextFactory[*FormResolvable[T], *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolver,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*iridiumContext.FormSubmitContext[T], error) {
			model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
			if err != nil {
				return nil, err
			}
			return iridiumContext.NewFormSubmitContext[T](r, w, model, v.Operation), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*iridiumContext.FormSubmitContext[T], error) {
			model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
			if err != nil {
				return nil, err
			}
			return iridiumContext.NewFormSubmitContext[T](r, w, model, v.Operation), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*iridiumContext.FormSubmitContext[T], error) {
			model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
			if err != nil {
				return nil, err
			}
			return iridiumContext.NewFormSubmitContext[T](r, w, model, v.Operation), nil
		},
	)

	// Main form render
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolver,
		func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data := v.DataCallback(ctx)
			result, err := v.ResolveRR(ctx.Model, ctx.Writer, ctx.Request, data, v.Operation)

			submitRoute, err := v.ResolveSlug(ctx.Request)
			submitVisible := v.Operation != enum.FormOperationView
			if err != nil && submitVisible {
				return &FormConcrete{}, err
			}
			if err != nil {
				submitRoute = v.Route
			}

			return &FormConcrete{
				FieldsArr:         result.Fields,
				SubmitRouteStr:    submitRoute,
				SubmitVisibleBool: submitVisible,
			}, nil
		},
	)

	// Live handler
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverLive,
		func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			if err != nil {
				return &FormConcrete{}, err
			}
			changedFieldName := ctx.Request.Header.Get("HX-Trigger-Name")
			if changedFieldName == "" {
				return &FormConcrete{}, fmt.Errorf("missing HX-Trigger-Name header")
			}

			result, err := v.HandleLiveRequest(
				changedFieldName, ctx.Model, ctx.Writer, ctx.Request, data.Values, v.Operation,
			)
			submitRoute, err := v.ResolveSlug(ctx.Request)
			submitVisible := v.Operation != enum.FormOperationView
			if err != nil && submitVisible {
				return &FormConcrete{}, err
			}
			if err != nil {
				submitRoute = v.Route
			}

			return &FormConcrete{
				FieldsArr:         result.Fields,
				SubmitRouteStr:    submitRoute,
				SubmitVisibleBool: submitVisible,
			}, nil
		},
	)

	// Action submit
	bootstrap.RegisterContextResolver[*FormResolvable[T], templ.Component, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverAction,
		func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (templ.Component, error) {
			data, err := helpers.GetFormData(ctx.Request)
			if err != nil {
				http.Error(ctx.Writer, "Could not get form data", 500)
				return nil, err
			}

			result, err := v.HandleActionRequest(ctx.Model, ctx.Writer, ctx.Request, data.Values, v.Operation)
			if !result.AllValidationPassed {
				submitRoute, err := v.ResolveSlug(ctx.Request)
				if err != nil {
					return nil, err
				}
				submitVisible := v.Operation != enum.FormOperationView
				concrete := FormConcrete{
					FieldsArr:         result.Fields,
					SubmitRouteStr:    submitRoute,
					SubmitVisibleBool: submitVisible,
				}
				return concrete.Component(), nil
			}

			v.ActionCallback(ctx, data.Values)
			return templ.NopComponent, nil
		},
	)
}
