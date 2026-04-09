package resource

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type BaseResource[T core.Model] struct {
	*IPanel.PanelNavElement
	*traits.Actionable
	name   string
	slug   string
	icon   *icon.Icon
	table  table.TableResolvable[T]
	form   form.FormDefinitionResolvable[T]
	driver driver.IDriver[T]
}

func NewResource[T core.Model](name string) *BaseResource[T] {
	slug := routes.Slugify(name)

	return &BaseResource[T]{
		name:            name,
		slug:            slug,
		PanelNavElement: IPanel.NewPanelNavElement(name, slug),
		Actionable:      traits.NewActionable(),
	}
}

func (r *BaseResource[T]) GetNavSubPages() []IPanel.IPanelNavElement {
	navigationElements := make([]IPanel.IPanelNavElement, 0)
	for _, p := range r.SubPages {
		if p.IsVisible() {
			navigationElements = append(navigationElements, p)
		}
	}
	return navigationElements
}
func (r *BaseResource[T]) GetSubPages() []IPanel.IPanelPage {
	return r.SubPages
}

func (r *BaseResource[T]) GetName() string                           { return r.name }
func (r *BaseResource[T]) GetSlug() string                           { return r.slug }
func (r *BaseResource[T]) GetIcon() *icon.Icon                       { return r.icon }
func (r *BaseResource[T]) GetTable() table.TableResolvable[T]        { return r.table }
func (r *BaseResource[T]) GetForm() form.FormDefinitionResolvable[T] { return r.form }

func (r *BaseResource[T]) Pages(pages ...IPanel.IPanelPage) *BaseResource[T] {
	// Register sub pages with prefixed slugs
	for _, p := range pages {
		p.Slug(r.slug + p.GetSlug())
		r.Actionable.PrefixedSubActionable(r.slug, p.GetCarrier())
	}
	r.SubPages = pages
	return r
}

func (r *BaseResource[T]) Driver(driver driver.IDriver[T]) *BaseResource[T] {
	r.driver = driver
	return r
}

func (r *BaseResource[T]) GetDriver() driver.IDriver[T] {
	return r.driver
}

func (r *BaseResource[T]) RegisterRoutes(mux wrapper.IMux) {
	for _, p := range r.GetSubPages() {
		p.RegisterRoutes(mux)
	}
}

func (r *BaseResource[T]) Slug(slug string) *BaseResource[T] {
	r.slug = slug
	r.PanelNavElement.NavSlug = slug
	return r
}

// Navigation

func (r *BaseResource[T]) NavigationHidden() *BaseResource[T] {
	r.PanelNavElement.NavVisible = true
	return r
}

func (r *BaseResource[T]) NavigationOrder(o int) *BaseResource[T] {
	r.PanelNavElement.NavOrderInt = o
	return r
}

func (r *BaseResource[T]) NavigationGroup(group string) *BaseResource[T] {
	r.PanelNavElement.NavGroupStr = group
	return r
}

func (r *BaseResource[T]) NavigationIcon(icon *icon.Icon) *BaseResource[T] {
	r.icon = icon
	r.PanelNavElement.NavIcon = icon
	return r
}

func (r *BaseResource[T]) NavigationLabel(label string) *BaseResource[T] {
	r.PanelNavElement.NavName = label
	return r
}
