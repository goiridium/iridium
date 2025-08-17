package presenter

import (
	"context"
	iridiumContext "github.com/asosick/iridium/core/context"
	"io"
	"net/http"

	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/widget/concrete"
	"github.com/asosick/iridium/core/widget/resolvable"
	"github.com/asosick/iridium/view/widgets"
)

// RegisterFrameworkDefaults wires up default mappings from concrete types to views.
// Users can override by registering the same type with a different name, or by setting a ViewName on their value.
func RegisterFrameworkDefaults(reg *Registry) {
	// Default ChartWidget mapping (concrete -> view)
	RegisterResolver[resolvable.ResolvableChartWidget](reg, func(w http.ResponseWriter, r *http.Request, v resolvable.ResolvableChartWidget) (Resolvable, error) {
		return ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
			widgetCtx := iridiumContext.NewWidgetContext(r, w)
			resolved := v.Resolve(widgetCtx)
			return resolved, nil
		}), nil
	})

	RegisterView[*concrete.ConcreteChartWidget](reg, DefaultViewName, func(v *concrete.ConcreteChartWidget) (templ.Component, error) {
		cw := &widgets.ChartWidget{
			ConcreteChartWidget: *v,
		}
		// templ method component generated as `Component(cw *ChartWidget) templ.Component`
		return cw.Component(), nil
	})

	// Optional: if your resolvable chart widget type implements presenter.Resolvable,
	// Service.present() will auto-resolve it — no explicit resolver registration needed.
	_ = resolvable.ResolvableChartWidget{} // keep import if needed
}

// Default decorator constructors and registration.
// These run automatically (see presenter.go init()) but can be customized by users via SVC.UseDecorators(...).

// WithContainer wraps a component in a generic container.
// Keep it minimal to avoid conflicting with the widget's internal layout.
func WithContainer(class string) Decorator {
	return func(child templ.Component) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w, `<div class="`+class+`">`); err != nil {
				return err
			}
			if err := child.Render(ctx, w); err != nil {
				return err
			}
			_, _ = io.WriteString(w, `</div>`)
			return nil
		})
	}
}

// WithDataAttrs adds a data attribute wrapper for analytics or hooks.
func WithDataAttrs(attrs map[string]string) Decorator {
	return func(child templ.Component) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, _ = io.WriteString(w, "<div")
			for k, v := range attrs {
				_, _ = io.WriteString(w, ` data-`+k+`="`+v+`"`)
			}
			_, _ = io.WriteString(w, ">")
			if err := child.Render(ctx, w); err != nil {
				return err
			}
			_, _ = io.WriteString(w, "</div>")
			return nil
		})
	}
}

func RegisterDefaultDecorators(s *Service) {
	// Example: a light container and a data hook. Users can replace/append later.
	s.UseDecorators(
		WithContainer("ir-container"),
		WithDataAttrs(map[string]string{"widget": "chart"}),
	)
}
