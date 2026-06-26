package form

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	iridiumContext "github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget"
)

func RegisterFormWidgetResolvers[T core.Model]() {
	widget.RegisterWidgetResolversWithContext[*iridiumContext.Widget]()
	registerFormWidgetResolverOnce[*FormWidgetResolvable[T]](func() {
		registerFormWidgetResolver[T]()
	})
}

func registerFormWidgetResolver[T core.Model]() {
	bootstrap.RegisterContextFactory[*FormWidgetResolvable[T], *iridiumContext.Widget](
		resolvers.FormWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, _ *FormWidgetResolvable[T]) (*iridiumContext.Widget, error) {
			return iridiumContext.NewWidgetContext(r, w), nil
		},
	)

	// Resolve TableWidget -> TableWidgetInstance using the widget context
	bootstrap.RegisterContextResolver[*FormWidgetResolvable[T], *FormWidgetInstance, *iridiumContext.Widget](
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
