package resource

import (
	"strings"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page"
	page2 "github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type BaseResource[T any] struct {
	page.Navigable
	*traits.Actionable
	name  string
	slug  string
	icon  *icon.Icon
	table table.TableResolvable[T]
	form  form.FormDefinition[T]
	// headerActions []action.IResolvableAction
	pages  []page2.IPanelPage
	driver driver.IDriver[T]
}

func NewResource[T any](name string) *BaseResource[T] {
	batch.RegisterUserType[T]()
	slug := "/" + strings.ToLower(strings.ReplaceAll(name, " ", "-"))

	return &BaseResource[T]{
		name: name,
		slug: slug,
		Navigable: page.Navigable{
			NavName: name,
			NavSlug: slug,
		},
		pages:      make([]page2.IPanelPage, 0),
		Actionable: traits.NewActionable(),
	}
}

func (r *BaseResource[T]) GetNavSubPages() []navigation.INavigationElement {
	navigationElements := make([]navigation.INavigationElement, 0)
	for _, p := range r.pages {
		if p.IsVisible() {
			navigationElements = append(navigationElements, p)
		}
	}
	return navigationElements
}
func (r *BaseResource[T]) GetSubPages() []page2.IPanelPage {
	return r.pages
}

func (r *BaseResource[T]) GetName() string                    { return r.name }
func (r *BaseResource[T]) GetSlug() string                    { return r.slug }
func (r *BaseResource[T]) GetIcon() *icon.Icon                { return r.icon }
func (r *BaseResource[T]) GetTable() table.TableResolvable[T] { return r.table }
func (r *BaseResource[T]) GetForm() form.FormDefinition[T]    { return r.form }

// func (r *BaseResource[T]) GetHeaderActions() []action.IResolvableAction { return r.headerActions }

//func (r *BaseResource[T]) Table(table table.TableResolvable[T]) *BaseResource[T] {
//	if r.driver == nil {
//		logger.Assert("ModelDriver is not initialized for resource when creating table.")
//	}
//	if table.ModelDriver == nil {
//		table.ModelDriver = r.driver
//	}
//	r.table = table
//	r.table.ModelDriver = r.driver
//	return r
//}
//
//func (r *BaseResource[T]) Form(form form.FormDefinition[T]) *BaseResource[T] {
//	if r.driver == nil {
//		logger.Assert("Model Driver is not initialized for resource when creating form.")
//
//	}
//	if form.ModelDriver == nil {
//		form.ModelDriver = r.driver
//	}
//	r.form = form
//	return r
//}

func (r *BaseResource[T]) Icon(icon *icon.Icon) *BaseResource[T] {
	r.icon = icon
	r.Navigable.NavIcon = icon
	return r
}

func (r *BaseResource[T]) NavGroup(group string) *BaseResource[T] {
	r.Navigable.NavGroupStr = group
	return r
}

// TODO - FIX & Update. This implementation is wrong
func (r *BaseResource[T]) HasOneSearchableField() bool {
	return true
}

func (r *BaseResource[T]) Pages(pages ...page2.IPanelPage) *BaseResource[T] {
	// Register sub pages with prefixed slugs
	for _, p := range pages {
		p.ISetSlug(r.slug + p.GetSlug())
		r.Actionable.PrefixedSubActionable(r.slug, p.GetCarrier())
	}
	r.pages = pages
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
	r.Actionable.Execute(mux)
	for _, p := range r.GetSubPages() {
		p.RegisterRoutes(mux)
	}
}
