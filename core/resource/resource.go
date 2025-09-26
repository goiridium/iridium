package resource

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	form2 "github.com/iridiumgo/iridium/core/page/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	table2 "github.com/iridiumgo/iridium/core/page/table"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type BaseResource[T any] struct {
	page.Navigable
	name          string
	slug          string
	icon          *icon.Icon
	table         table.TableResolvable[T]
	form          form.FormDefinition[T]
	headerActions []action.IResolvableAction
	pages         []panel.IPanelPageResolvable
	driver        driver.IDriver[T]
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
		pages: make([]panel.IPanelPageResolvable, 0),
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
func (r *BaseResource[T]) GetSubPages() []panel.IPanelPageResolvable {
	return r.pages
}

func (r *BaseResource[T]) GetName() string                              { return r.name }
func (r *BaseResource[T]) GetSlug() string                              { return r.slug }
func (r *BaseResource[T]) GetIcon() *icon.Icon                          { return r.icon }
func (r *BaseResource[T]) GetTable() table.TableResolvable[T]           { return r.table }
func (r *BaseResource[T]) GetForm() form.FormDefinition[T]              { return r.form }
func (r *BaseResource[T]) GetHeaderActions() []action.IResolvableAction { return r.headerActions }

func (r *BaseResource[T]) Table(table table.TableResolvable[T]) *BaseResource[T] {
	if r.driver == nil {
		logger.Assert("ModelDriver is not initialized for resource when creating table.")
		if table.ModelDriver == nil {
			table.ModelDriver = r.driver
		}
	}
	r.table = table
	r.table.ModelDriver = r.driver
	return r
}

func (r *BaseResource[T]) Form(form form.FormDefinition[T]) *BaseResource[T] {
	if r.driver == nil {
		logger.Assert("Model Driver is not initialized for resource when creating form.")
		if form.ModelDriver == nil {
			form.ModelDriver = r.driver
		}
	}
	r.form = form
	return r
}

func (r *BaseResource[T]) HeaderActions(actions ...action.IResolvableAction) *BaseResource[T] {
	for _, a := range actions {
		a.ISetSlug(r.GetSlug() + "/action/" + a.GetSlug())
	}
	r.headerActions = actions
	return r
}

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

func (r *BaseResource[T]) Pages(pages ...panel.IPanelPageResolvable) *BaseResource[T] {
	r.pages = pages
	return r
}

func (r *BaseResource[T]) NewResourceFormPage(name string, operation enum.FormOperation, slug string, resolveSlug func(r *http.Request) (string, error), action func(ctx *context.FormSubmitContext[T], data url.Values) error, dataCallback func(ctx *context.FormSubmitContext[T]) (url.Values, error)) *form2.FormPage[T] {
	formCopy := r.form.Copy()
	for _, f := range formCopy.FieldsArr {
		f.ISetFormRoute(resolveSlug)
	}
	return &form2.FormPage[T]{
		PanelPageResolvable: panel.PanelPageResolvable{
			BasePage: page.BasePage{
				Name: name,
				Slug: slug,
			},
			Navigable: page.Navigable{
				NavName:         name,
				NavSlug:         slug,
				NavGroupVisible: false,
			},
		},
		Form: *form.NewConcreteForm[T](r.slug + "/" + name).
			SetFormDefinition(*formCopy).
			SetActionCallback(action).
			SetDataCallback(dataCallback).
			SetResolveSlug(resolveSlug).
			SetOperation(operation),
	}
}

func (r *BaseResource[T]) NewResourceListPage(name string, slug string) *table2.TablePageResolvable[T] {
	return &table2.TablePageResolvable[T]{
		PanelPageResolvable: panel.PanelPageResolvable{
			BasePage: page.BasePage{
				Name: name,
				Slug: slug,
			},
			Navigable: page.Navigable{
				NavName:         name,
				NavSlug:         slug,
				NavGroupVisible: false,
			},
		},
		Table: r.table,
	}
}

func (r *BaseResource[T]) Driver(driver driver.IDriver[T]) *BaseResource[T] {
	r.driver = driver
	return r
}

func (r *BaseResource[T]) GetDriver() driver.IDriver[T] {
	return r.driver
}

func (r *BaseResource[T]) ResolveActions(w http.ResponseWriter, req *http.Request) []action.IActionConcrete {
	var actions []action.IActionConcrete
	for _, a := range r.headerActions {
		actions = append(actions, a.Resolve(w, req))
	}
	return actions
}

func (r *BaseResource[T]) RegisterRoutes(mux wrapper.IMux) {
	for _, a := range r.GetHeaderActions() {
		route := a.GetSlug()
		mux.HandleFunc(route, a.HandleRegisterFunc)
	}

	for _, p := range r.GetSubPages() {
		p.RegisterRoutes(mux)
	}
}
