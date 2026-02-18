package repeater

import (
	"encoding/json"
	"net/http"
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/network/helpers"
)

func RegisterRepeaterResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*RepeaterResolvable[T], *RepeaterConcrete, *ctxPage.Field[T]](
		resolvers.RepeaterResolver, func(ctx *ctxPage.Field[T], v *RepeaterResolvable[T]) (*RepeaterConcrete, error) {
			slug, _ := v.SlugResolver(ctx)
			slug = ctx.GetPanelPath() + v.AddRoute

			rc := &RepeaterConcrete{
				BaseFormFieldLayoutConcrete: v.BaseFormFieldLayoutResolvable.Resolve(ctx),
				DuplicateableBool:           v.DuplicateableBool.Get(ctx),
				DeleteableBool:              v.DeleteableBool.Get(ctx),
				CollapsableBool:             v.CollapsableBool.Get(ctx),
				ReorderableBool:             v.ReorderableBool.Get(ctx),
				ResolvedJson:                "[]",
				AddRequestRoute:             slug,
			}

			var err error
			rc.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(&rc.BaseFormFieldConcrete, ctx)
			rc.AttributesMap["hx-trigger"] = "add_repeater from:body"
			if err != nil {
				return nil, err
			}

			if ctx.Model != nil {
				val := reflect.ValueOf(ctx.Model)
				if val.Kind() == reflect.Pointer {
					val = val.Elem()
				}

				// Find the field by the name of the repeater
				fieldVal := val.FieldByName(v.GetName())
				if fieldVal.IsValid() && fieldVal.Kind() == reflect.Slice {
					// Convert the slice to a JSON string
					// This will automatically handle the Nested struct fields
					bytes, err := json.Marshal(fieldVal.Interface())
					if err == nil {
						rc.ResolvedJson = string(bytes)
					}
				}
			}
			return rc, nil
		},
	)
	RegisterRepeaterCardResolvers[T]()

	bootstrap.RegisterActionContextFactoryAllRoutes[*RepeaterResolvable[T], *ctxPage.FormSubmit[T]](
		func(w http.ResponseWriter, r *http.Request, v *RepeaterResolvable[T]) (*ctxPage.FormSubmit[T], error) {
			dr := v.ModelDriver
			model, targetId, _ := driver.GetModelFromRequest(r, dr)
			data, err := helpers.GetFormData(r)
			if err != nil {
				return nil, err
			}

			ctx := ctxPage.NewFormSubmitContextWithTargetId[T](r, w, model, "", targetId, dr)
			ctx.Data = data.Values
			return ctx, nil
		},
	)
}
