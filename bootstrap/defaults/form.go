package defaults

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/network/helpers"
	"github.com/gorilla/schema"
	"net/http"
)

var decoder = schema.NewDecoder()

func RegisterFormResolvers[T any]() {
	bootstrap.RegisterNamedResolver[form.ConcreteForm[T]](bootstrap.FormResolver,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				ctx := iridiumContext.FormSubmitContext[T]{
					Context:   iridiumContext.NewContext(r, w),
					Operation: v.Operation,
				}
				data := v.DataCallback(ctx)
				model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))
				//if err != nil {
				//	return nil, err
				//}
				fields := v.ResolveRR(model, w, r, data, v.Operation)
				var submitRoute string
				submitRoute, err = v.ResolveSlug(r)
				if err != nil {
					return nil, err
				}

				submitVisible := v.Operation != enum.FormOperationView

				return form.FormInstance{
					Fields:        fields,
					SubmitRoute:   submitRoute,
					SubmitVisible: submitVisible,
				}, nil
			}), nil
		})
	bootstrap.RegisterNamedResolver[form.ConcreteForm[T]](bootstrap.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v form.ConcreteForm[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				err := r.ParseForm()
				var formInstance T
				err = decoder.Decode(&formInstance, r.PostForm)
				if err != nil {
					return nil, err
				}
				//ctx := iridiumContext.FormSubmitContext[T]{
				//	Context:   iridiumContext.NewContext(r, w),
				//	Operation: v.Operation,
				//}
				var data *helpers.FormData
				data, err = helpers.GetFormData(r)
				model, err := driver.GetModelFromRequest(r, drivers.NewGormDriver[T](database.DB))

				changedFieldName := r.Header.Get("HX-Trigger-Name")

				fields := v.HandleLiveRequest(changedFieldName, model, w, r, data.Values, v.Operation)
				var submitRoute string
				submitRoute, err = v.ResolveSlug(r)
				if err != nil {
					submitRoute = v.Route
				}
				submitVisible := v.Operation != enum.FormOperationView

				return form.FormInstance{
					Fields:        fields,
					SubmitRoute:   submitRoute,
					SubmitVisible: submitVisible,
				}, nil
			}), nil
		})
	bootstrap.RegisterNamedResolver[form.ConcreteForm[T]](bootstrap.FormResolverAction,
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
				fields, passed := v.Form.ResolveAndValidate(model, w, r, data.Values, v.Operation)
				var submitRoute string
				submitRoute, err = v.ResolveSlug(r)
				if err != nil {
					return nil, err
				}
				if !passed {
					submitVisible := v.Operation != enum.FormOperationView
					return form.FormInstance{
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
