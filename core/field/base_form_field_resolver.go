package field

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/attributes"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/context/ctxkeys"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

func RegisterBaseFormField[T any]() {
	type ty = BaseFormFieldResolvable[*iridiumContext.FieldContext[T]]

	bootstrap.RegisterNamedResolver[ty](
		resolvers.BaseFormFieldResolver,
		func(w http.ResponseWriter, r *http.Request, bf ty) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := &iridiumContext.FieldContext[T]{Context: iridiumContext.NewContext(r, w)}
					bcff := BaseFormFieldConcrete{
						BaseFieldConcrete: bootstrap.ResolveToConcreteSafe[BaseFieldResolvable[*iridiumContext.FieldContext[T]], BaseFieldConcrete](
							w, r, resolvers.BaseFieldResolver, bf.BaseFieldResolvable,
						),
						CLive:     bf.LiveBool.Get(ctx),
						CDebounce: bf.DebounceStr.Get(ctx),
					}
					bcff.AttributesMap = generateAttributes(bf, ctx)
					return bcff, nil
				},
			), nil
		},
	)

}

func generateAttributes[T any](bf BaseFormFieldResolvable[*iridiumContext.FieldContext[T]], context *iridiumContext.FieldContext[T]) map[string]any {
	var att = map[string]any{}
	if bf.LiveBool.Get(context) == true {
		panel := context.Request.Context().Value(ctxkeys.PanelPath)
		if panel == nil {
			panel = ""
		}
		panelStr := panel.(string)
		if context.Request == nil {
			logger.Assert("Request is nil")
		}
		if bf.FormRouteFn == nil {
			logger.Assert("FormRouteFn is nil")
		}
		path, err := bf.FormRouteFn(context.Request)
		if err != nil {
			logger.Error("Error generating form route: %s", err.Error())
		}
		url := panelStr + path + "/form/live"

		att = util.MergeMaps(att, attributes.LiveFieldAttributes(url, bf.DebounceStr.Get(context)))
	}
	return att
}
