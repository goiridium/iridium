package widget

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
)

func RegisterWidgetResolvers[T core.Model]() {
	bootstrap.RegisterContextFactory[*WidgetResolvable[*ctxWidget.Widget], *ctxWidget.Widget](
		resolvers.WidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v *WidgetResolvable[*ctxWidget.Widget]) (*ctxWidget.Widget, error) {
			return ctxWidget.NewWidgetContext(r, w), nil
		},
	)
	bootstrap.RegisterContextResolver[*WidgetResolvable[*ctxWidget.Widget], *WidgetConcrete, *ctxWidget.Widget](
		resolvers.WidgetResolver,
		func(ctx *ctxWidget.Widget, v *WidgetResolvable[*ctxWidget.Widget]) (*WidgetConcrete, error) {
			return &WidgetConcrete{
				Slug:          v.Slug,
				Name:          v.GetName(ctx),
				LazyLoad:      v.IsLazyLoad(ctx),
				Hidden:        v.IsHidden(ctx),
				ColumnSpanMap: v.GetColumnSpan(ctx),
			}, nil
		},
	)

	// For field context pages - say its on a an edit page and needs access to form values
	bootstrap.RegisterContextResolver[*WidgetResolvable[*ctxForm.Field[T]], *WidgetConcrete, *ctxForm.Field[T]](
		resolvers.WidgetResolver,
		func(ctx *ctxForm.Field[T], v *WidgetResolvable[*ctxForm.Field[T]]) (*WidgetConcrete, error) {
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
