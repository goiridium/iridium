package widget

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterWidgetResolvers[T core.Model]() {
	RegisterWidgetResolversWithContext[*ctxwidget.Widget]()
	RegisterWidgetResolversWithContext[*ctxform.Field[T]]()
}

func RegisterWidgetResolversWithContext[Context ctxbase.CustomContext]() {
	registerWidgetResolverOnce[*WidgetResolvable[Context]](func() {
		registerWidgetResolver[Context]()
	})
}

func registerWidgetResolver[Context ctxbase.CustomContext]() {
	widgetContextFactoryOnce.Do(func() {
		registry.RegisterContextFactory[*WidgetResolvable[*ctxwidget.Widget], *ctxwidget.Widget](
			resolvers.WidgetResolver,
			func(w http.ResponseWriter, r *http.Request, v *WidgetResolvable[*ctxwidget.Widget]) (*ctxwidget.Widget, error) {
				return ctxwidget.NewWidgetContext(r, w), nil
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
