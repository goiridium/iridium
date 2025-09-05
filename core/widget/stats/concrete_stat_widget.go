package stats

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
)

type ConcreteStatWidget struct {
	widget.ConcreteWidget
	Stats []ConcreteStat
}

type ConcreteStat struct {
	Name        string
	Title       string
	Description string
	Icon        *icon.Icon
}

func (csw *ConcreteStatWidget) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ConcreteStatWidget](views.StatWidget, csw))
}

func (csw *ConcreteStatWidget) GetSlug() string {
	return csw.Slug
}
