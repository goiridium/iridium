package typed

import (
	"errors"
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/network/helpers"
)

func RegisterFormResolvers[T any]() {
	bootstrap.RegisterNamedResolver[form.FormResolvable[T]](
		resolvers.FormResolver,
		func(w http.ResponseWriter, r *http.Request, v form.FormResolvable[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))

					ctx := &iridiumContext.FormSubmitContext[T]{
						Context:   iridiumContext.NewContext(r, w),
						Operation: v.Operation,
						Model:     model,
					}
					data := v.DataCallback(ctx)
					fields := v.ResolveRR(model, w, r, data, v.Operation)
					var submitRoute string
					submitRoute, err = v.ResolveSlug(r)
					submitVisible := v.Operation != enum.FormOperationView

					if err != nil {
						if submitVisible {
							return nil, err
						}
						submitRoute = v.Route
					}

					return form.FormConcrete{
						FieldsArr:         fields,
						SubmitRouteStr:    submitRoute,
						SubmitVisibleBool: submitVisible,
					}, nil
				},
			), nil
		},
	)
	bootstrap.RegisterNamedResolver[form.FormResolvable[T]](
		resolvers.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v form.FormResolvable[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					data, err := helpers.GetFormData(r)
					model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
					changedFieldName := r.Header.Get("HX-Trigger-Name")
					if changedFieldName == "" {
						logger.Error("Could not get changed field name from HX-Trigger-Name header. Aborting...")
						return nil, errors.New("Could not get changed field name from HX-Trigger-Name header. Aborting...")
					}

					fields := v.HandleLiveRequest(changedFieldName, model, w, r, data.Values, v.Operation)
					var submitRoute string
					submitRoute, err = v.ResolveSlug(r)
					submitVisible := v.Operation != enum.FormOperationView

					if err != nil {
						if submitVisible {
							return nil, err
						}
						submitRoute = v.Route
					}

					return form.FormConcrete{
						FieldsArr:         fields,
						SubmitRouteStr:    submitRoute,
						SubmitVisibleBool: submitVisible,
					}, nil
				},
			), nil
		},
	)
	bootstrap.RegisterNamedResolver[form.FormResolvable[T]](
		resolvers.FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v form.FormResolvable[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					data, err := helpers.GetFormData(r)
					if err != nil {
						http.Error(w, "Could not get form data", 500)
						return nil, err
					}
					model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
					fields, passed := v.HandleActionRequest(model, w, r, data.Values, v.Operation)
					var submitRoute string
					submitRoute, err = v.ResolveSlug(r)
					if err != nil {
						return nil, err
					}
					if !passed {
						submitVisible := v.Operation != enum.FormOperationView
						return form.FormConcrete{
							FieldsArr:         fields,
							SubmitRouteStr:    submitRoute,
							SubmitVisibleBool: submitVisible,
						}, nil
					}

					ctx := &iridiumContext.FormSubmitContext[T]{
						Context:   iridiumContext.NewContext(r, w),
						Operation: v.Operation,
						Model:     model,
					}
					v.ActionCallback(ctx, data.Values)
					return templ.NopComponent, nil
				},
			), nil
		},
	)
}
