package widget

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

func RegisterWidgetResolvers[T core.Model]() {
	bootstrap.RegisterContextFactory[*WidgetResolvable[*context.Widget], *context.Widget](
		resolvers.WidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v *WidgetResolvable[*context.Widget]) (*context.Widget, error) {
			return context.NewWidgetContext(r, w), nil
		},
	)
	bootstrap.RegisterContextResolver[*WidgetResolvable[*context.Widget], *WidgetConcrete, *context.Widget](
		resolvers.WidgetResolver,
		func(ctx *context.Widget, v *WidgetResolvable[*context.Widget]) (*WidgetConcrete, error) {
			return &WidgetConcrete{
				Slug:     v.Slug,
				Name:     v.GetName(ctx),
				LazyLoad: v.IsLazyLoad(ctx),
				Hidden:   v.IsHidden(ctx),
			}, nil
		},
	)

	// For field context pages - say its on a an edit page and needs access to form values
	bootstrap.RegisterContextResolver[*WidgetResolvable[*ctxPage.Field[T]], *WidgetConcrete, *ctxPage.Field[T]](
		resolvers.WidgetResolver,
		func(ctx *ctxPage.Field[T], v *WidgetResolvable[*ctxPage.Field[T]]) (*WidgetConcrete, error) {
			return &WidgetConcrete{
				Slug:     v.Slug,
				Name:     v.GetName(ctx),
				LazyLoad: v.IsLazyLoad(ctx),
				Hidden:   v.IsHidden(ctx),
			}, nil
		},
	)
}
