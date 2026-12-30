package stats

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type StatsWidgetConcrete struct {
	widget.WidgetConcrete
	Stats []StatConcrete
}

func (csw *StatsWidgetConcrete) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.StatWidget, csw)
}

func (csw *StatsWidgetConcrete) GetSlug() string {
	return csw.Slug
}
