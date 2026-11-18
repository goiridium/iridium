package widget

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterWidgetResolvers[T core.Model]() {
	RegisterWidgetResolversWithContext[*ctxWidget.Widget]()
	RegisterWidgetResolversWithContext[*ctxForm.Field[T]]()
}

func RegisterWidgetResolversWithContext[Context ctxBase.CustomContext]() {
	registerWidgetResolverOnce[*WidgetResolvable[Context]](func() {
		registerWidgetResolver[Context]()
	})
}

func registerWidgetResolver[Context ctxBase.CustomContext]() {
	widgetContextFactoryOnce.Do(func() {
		registry.RegisterContextFactory[*WidgetResolvable[*ctxWidget.Widget], *ctxWidget.Widget](
			resolvers.WidgetResolver,
			func(w http.ResponseWriter, r *http.Request, v *WidgetResolvable[*ctxWidget.Widget]) (*ctxWidget.Widget, error) {
				return ctxWidget.NewWidgetContext(r, w), nil
			},
		)
	})
	registry.RegisterContextResolver[*WidgetResolvable[Context], *WidgetConcrete, Context](
		resolvers.WidgetResolver,
		func(ctx Context, v *WidgetResolvable[Context]) (*WidgetConcrete, error) {
			return &WidgetConcrete{
				Slug:          v.Slug,
				LabelStr:      v.GetLabel(ctx),
				HiddenBool:    v.IsHidden(ctx),
				ColumnSpanMap: v.GetColumnSpan(ctx),
			}, nil
		},
	)
}
