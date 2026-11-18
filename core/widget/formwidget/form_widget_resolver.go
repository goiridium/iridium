package formwidget

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	iridiumContext "github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterFormWidgetResolvers[T core.Model]() {
	widget.RegisterWidgetResolversWithContext[*iridiumContext.Widget]()
	registerFormWidgetResolverOnce[*FormWidgetResolvable[T]](func() {
		registerFormWidgetResolver[T]()
	})
}

func registerFormWidgetResolver[T core.Model]() {
	registry.RegisterContextFactory[*FormWidgetResolvable[T], *iridiumContext.Widget](
		resolvers.FormWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, _ *FormWidgetResolvable[T]) (*iridiumContext.Widget, error) {
			return iridiumContext.NewWidgetContext(r, w), nil
		},
	)

	// Resolve TableWidget -> TableWidgetInstance using the widget context
	registry.RegisterContextResolver[*FormWidgetResolvable[T], *FormWidgetInstance, *iridiumContext.Widget](
		resolvers.FormWidgetResolver,
		func(ctx *iridiumContext.Widget, v *FormWidgetResolvable[T]) (*FormWidgetInstance, error) {
			// Resolve table instance via registry (uses Column from table resolver factory)
			comp, err := v.Form.ResolveConcreteRaw(ctx.Writer, ctx.Request)

			if err != nil {
				return nil, err
			}

			return &FormWidgetInstance{
				WidgetConcrete: v.WidgetResolvable.Resolve(ctx),
				Form:           comp,
			}, nil
		},
	)
}
