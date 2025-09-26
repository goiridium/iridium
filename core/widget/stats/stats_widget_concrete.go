package stats

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/widget"
)

type StatsWidgetConcrete struct {
	widget.WidgetConcrete
	Stats []StatConcrete
}

func (csw *StatsWidgetConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.StatWidget, csw)
}

func (csw *StatsWidgetConcrete) GetSlug() string {
	return csw.Slug
}
