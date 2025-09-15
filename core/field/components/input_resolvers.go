package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/attributes"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/context/ctxkeys"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

func RegisterInput[T any]() {
	bootstrap.RegisterContextResolver[*InputResolvable[T], *InputConcrete, *iridiumContext.FieldContext[T]](
		resolvers.InputResolver,
		func(ctx *iridiumContext.FieldContext[T], i *InputResolvable[T]) (*InputConcrete, error) {
			inputConcrete := &InputConcrete{
				BaseFormFieldConcrete: *bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldResolvable[T], *field.BaseFormFieldConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldResolver, &i.BaseFormFieldResolvable,
				),
				TextStr:        i.TextStr.Get(ctx),
				ActionFn:       i.ActionFn.Get(ctx),
				DescriptionStr: i.DescriptionStr.Get(ctx),
				InlineBool:     i.InlineBool.Get(ctx),
				SuffixIconObj:  i.SuffixIconObj.Get(ctx),
				PrefixIconObj:  i.PrefixIconObj.Get(ctx),
			}
			inputConcrete.AttributesMap = generateAttributes(i, ctx)
			return inputConcrete, nil
		},
	)

}

func generateAttributes[T any](bf *InputResolvable[T], context *iridiumContext.FieldContext[T]) map[string]any {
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
