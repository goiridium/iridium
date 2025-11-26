package widget

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterWidgetResolvers[T core.Model]() {
	bootstrap.RegisterContextFactory[*WidgetResolvable[*context.WidgetContext], *context.WidgetContext](
		resolvers.WidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v *WidgetResolvable[*context.WidgetContext]) (*context.WidgetContext, error) {
			return context.NewWidgetContext(r, w), nil
		},
	)
	bootstrap.RegisterContextResolver[*WidgetResolvable[*context.WidgetContext], *WidgetConcrete, *context.WidgetContext](
		resolvers.WidgetResolver,
		func(ctx *context.WidgetContext, v *WidgetResolvable[*context.WidgetContext]) (*WidgetConcrete, error) {
			return &WidgetConcrete{
				Slug:     v.Slug,
				Name:     v.GetName(ctx),
				LazyLoad: v.IsLazyLoad(ctx),
				Hidden:   v.IsHidden(ctx),
			}, nil
		},
	)

	// For field context pages - say its on a an edit page and needs access to form values
	bootstrap.RegisterContextResolver[*WidgetResolvable[*context.FieldContext[T]], *WidgetConcrete, *context.FieldContext[T]](
		resolvers.WidgetResolver,
		func(ctx *context.FieldContext[T], v *WidgetResolvable[*context.FieldContext[T]]) (*WidgetConcrete, error) {
			return &WidgetConcrete{
				Slug:     v.Slug,
				Name:     v.GetName(ctx),
				LazyLoad: v.IsLazyLoad(ctx),
				Hidden:   v.IsHidden(ctx),
			}, nil
		},
	)
}
