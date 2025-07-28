package resource

import (
	"iridium/core/action"
	"iridium/core/context"
	"iridium/core/driver"
	"iridium/core/form"
	"iridium/core/form/tree"
	"iridium/core/page"
	"iridium/core/table"
	"strings"
)

type BaseResource[T any] struct {
	model         interface{}
	name          string
	slug          string
	icon          string
	table         table.ResolvableTable[T]
	form          form.ResolvableForm[T]
	headerActions []action.ConcreteAction[T]
	pages         []page.FormPage[T]
	driver        driver.Driver[T]
}

func NewResource[T any](name string) *BaseResource[T] {
	slug := "/admin/" + strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	return &BaseResource[T]{
		name:  name,
		slug:  slug,
		pages: make([]page.FormPage[T], 0),
	}
}

func (r *BaseResource[T]) GetPages() []page.FormPage[T] {
	return r.pages
}

func (r *BaseResource[T]) GetModel() interface{}                        { return r.model }
func (r *BaseResource[T]) GetName() string                              { return r.name }
func (r *BaseResource[T]) GetSlug() string                              { return r.slug }
func (r *BaseResource[T]) GetIcon() string                              { return r.icon }
func (r *BaseResource[T]) GetTable() table.ResolvableTable[T]           { return r.table }
func (r *BaseResource[T]) GetForm() form.ResolvableForm[T]              { return r.form }
func (r *BaseResource[T]) GetHeaderActions() []action.ConcreteAction[T] { return r.headerActions }

func (r *BaseResource[T]) SetTable(table table.ResolvableTable[T]) *BaseResource[T] {
	r.table = table
	return r
}

func (r *BaseResource[T]) SetModel(model interface{}) *BaseResource[T] {
	r.model = model
	return r
}

func (r *BaseResource[T]) SetForm(form form.ResolvableForm[T]) *BaseResource[T] {
	r.form = form
	return r
}

func (r *BaseResource[T]) SetHeaderActions(actions ...action.ConcreteAction[T]) *BaseResource[T] {
	r.headerActions = actions
	return r
}

func (r *BaseResource[T]) SetIcon(icon string) *BaseResource[T] {
	r.icon = icon
	return r
}

// TODO - FIX & Update. This implementation is wrong
func (r *BaseResource[T]) HasOneSearchableField() bool {
	for _, columm := range r.table.Columns.Values() {
		if columm.GetKey() == "" {
			return true
		}
	}
	return false
}

func (r *BaseResource[T]) SetPages(pages ...page.FormPage[T]) *BaseResource[T] {
	r.pages = pages
	return r
}

func (r *BaseResource[T]) NewResourcePage(name string, slug string, action func(ctx context.FormSubmitContext[T], data map[string]string), dataCallback func(ctx context.FormSubmitContext[T]) map[string]string) *page.FormPage[T] {
	return &page.FormPage[T]{
		BasePage: page.BasePage{
			Name: name,
		},
		Form:           tree.NewTreeForm[T](r.form.Fields...),
		DataCallback:   dataCallback,
		Route:          slug,
		LiveRoute:      slug + "/live",
		ActionRoute:    slug + "/action",
		ActionCallback: action,
	}
}

func (r *BaseResource[T]) SetDriver(driver driver.Driver[T]) *BaseResource[T] {
	r.driver = driver
	return r
}

func (r *BaseResource[T]) GetDriver() driver.Driver[T] {
	return r.driver
}
