package widget

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	irctx "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
)

func RegisterWidgetResolvers[T core.Model]() {
	RegisterWidgetResolversWithContext[*ctxWidget.Widget]()
	RegisterWidgetResolversWithContext[*ctxForm.Field[T]]()
}

func RegisterWidgetResolversWithContext[Context irctx.CustomContext]() {
	registerWidgetResolverOnce[*WidgetResolvable[Context]](func() {
		registerWidgetResolver[Context]()
	})
}

func registerWidgetResolver[Context irctx.CustomContext]() {
	widgetContextFactoryOnce.Do(func() {
		bootstrap.RegisterContextFactory[*WidgetResolvable[*ctxWidget.Widget], *ctxWidget.Widget](
			resolvers.WidgetResolver,
			func(w http.ResponseWriter, r *http.Request, v *WidgetResolvable[*ctxWidget.Widget]) (*ctxWidget.Widget, error) {
				return ctxWidget.NewWidgetContext(r, w), nil
			},
		)
	})
	bootstrap.RegisterContextResolver[*WidgetResolvable[Context], *WidgetConcrete, Context](
		resolvers.WidgetResolver,
		func(ctx Context, v *WidgetResolvable[Context]) (*WidgetConcrete, error) {
			return &WidgetConcrete{
				Slug:          v.Slug,
				Name:          v.GetName(ctx),
				LazyLoad:      v.IsLazyLoad(ctx),
				Hidden:        v.IsHidden(ctx),
				ColumnSpanMap: v.GetColumnSpan(ctx),
			}, nil
		},
	)
}
