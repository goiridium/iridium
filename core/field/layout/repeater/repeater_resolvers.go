package repeater

import (
	"encoding/json"
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

func RegisterRepeaterResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*RepeaterResolvable[T], *RepeaterConcrete, *ctxPage.FieldContext[T]](
		resolvers.RepeaterResolver, func(ctx *ctxPage.FieldContext[T], v *RepeaterResolvable[T]) (*RepeaterConcrete, error) {
			route, err := v.SlugResolver(ctx.Request)
			if err != nil {
				return nil, err
			}

			rc := &RepeaterConcrete{
				BaseFormFieldLayoutConcrete: v.BaseFormFieldLayoutResolvable.Resolve(ctx),
				DuplicateableBool:           v.DuplicateableBool.Get(ctx),
				DeleteableBool:              v.DeleteableBool.Get(ctx),
				CollapsableBool:             v.CollapsableBool.Get(ctx),
				ReorderableBool:             v.ReorderableBool.Get(ctx),
				ResolvedJson:                "[]",
				AddRequestRoute:             route + "/add",
			}
			if ctx.Model != nil {
				val := reflect.ValueOf(ctx.Model)
				if val.Kind() == reflect.Ptr {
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
}
