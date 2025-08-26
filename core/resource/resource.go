package resource

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
	form2 "github.com/asosick/iridium/core/page/form"
	table2 "github.com/asosick/iridium/core/page/table"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
	"net/url"
	"strings"
)

type BaseResource[T any] struct {
	name          string
	slug          string
	icon          string
	table         table.ResolvableTable[T]
	form          form.ResolvableForm[T]
	headerActions []action.IResolvableAction
	pages         []page.IResolvablePanelPage
	driver        driver.Driver[T]
}

func NewResource[T any](name string) *BaseResource[T] {
	slug := "/" + strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	return &BaseResource[T]{
		name:  name,
		slug:  slug,
		pages: make([]page.IResolvablePanelPage, 0),
	}
}

func (r *BaseResource[T]) GetPages() []page.IResolvablePanelPage {
	return r.pages
}

func (r *BaseResource[T]) GetName() string                              { return r.name }
func (r *BaseResource[T]) GetSlug() string                              { return r.slug }
func (r *BaseResource[T]) GetIcon() string                              { return r.icon }
func (r *BaseResource[T]) GetTable() table.ResolvableTable[T]           { return r.table }
func (r *BaseResource[T]) GetForm() form.ResolvableForm[T]              { return r.form }
func (r *BaseResource[T]) GetHeaderActions() []action.IResolvableAction { return r.headerActions }

func (r *BaseResource[T]) SetTable(table table.ResolvableTable[T]) *BaseResource[T] {
	if r.driver == nil {
		panic("Driver is not initialized for resource when creating table.")
	}
	r.table = table
	r.table.Driver = r.driver
	return r
}

func (r *BaseResource[T]) SetForm(form form.ResolvableForm[T]) *BaseResource[T] {
	r.form = form
	return r
}

func (r *BaseResource[T]) SetHeaderActions(actions ...action.IResolvableAction) *BaseResource[T] {
	for _, a := range actions {
		a.ISetSlug(r.GetSlug() + "/action/" + a.GetSlug())
	}
	r.headerActions = actions
	return r
}

func (r *BaseResource[T]) SetIcon(icon string) *BaseResource[T] {
	r.icon = icon
	return r
}

// TODO - FIX & Update. This implementation is wrong
func (r *BaseResource[T]) HasOneSearchableField() bool {
	return true
}

func (r *BaseResource[T]) SetPages(pages ...page.IResolvablePanelPage) *BaseResource[T] {

	r.pages = pages
	return r
}

func (r *BaseResource[T]) NewResourceFormPage(name string, operation enum.FormOperation, slug string, resolveSlug func(r *http.Request) (string, error), action func(ctx context.FormSubmitContext[T], data url.Values), dataCallback func(ctx context.FormSubmitContext[T]) url.Values) *form2.FormPage[T] {
	// Todo - this is an array of pointers, so this is causing all the posts to be /edit. We either need to copy this or do something else.

	fields := make([]field.ResolvableFormField[context.FieldContext[T]], len(r.form.Fields))
	for i, f := range r.form.Fields {
		fields[i] = f.Copy()
		fields[i].ISetFormRoute(resolveSlug)
	}
	return &form2.FormPage[T]{
		ResolvablePanelPage: page.ResolvablePanelPage{
			BasePage: page.BasePage{
				Name: name,
				Slug: slug,
			},
		},
		Form: *form.NewConcreteForm[T](r.slug + "/" + name).
			SetLifeCycleManager(r.form.FormLifeCycleManager).
			SetFields(fields...).
			SetActionCallback(action).
			SetDataCallback(dataCallback).
			SetResolveSlug(resolveSlug).
			SetOperation(operation),
	}
}

func (r *BaseResource[T]) NewResourceListPage(name string, slug string) *table2.TablePage[T] {
	return &table2.TablePage[T]{
		ResolvablePanelPage: page.ResolvablePanelPage{
			BasePage: page.BasePage{
				Name: name,
				Slug: slug,
			},
		},
		Table: r.table,
	}
}

func (r *BaseResource[T]) SetDriver(driver driver.Driver[T]) *BaseResource[T] {
	r.driver = driver
	return r
}

func (r *BaseResource[T]) GetDriver() driver.Driver[T] {
	return r.driver
}

func (r *BaseResource[T]) ResolveActions(w http.ResponseWriter, req *http.Request) []action.IConcreteAction {
	var actions []action.IConcreteAction
	for _, a := range r.headerActions {
		actions = append(actions, a.Resolve(w, req))
	}
	return actions
}

func (r *BaseResource[T]) RegisterRoutes(mux wrapper.Mux) {
	for _, a := range r.GetHeaderActions() {
		route := a.GetSlug()
		mux.HandleFunc(route, a.HandleRegisterFunc)
	}

	for _, p := range r.GetPages() {
		p.RegisterRoutes(mux)
	}
}
