package resource

import (
	"iridium/core/action"
	"iridium/core/form"
	"iridium/core/table"
	"strings"
)

type BaseResource[T any] struct {
	model         interface{}
	name          string
	slug          string
	icon          string
	table         table.Table[T]
	form          form.BaseResourceForm[T]
	headerActions []action.ConcreteAction[T]
	pages         []BaseResourcePage[T]
}

func NewResource[T any](name string) *BaseResource[T] {
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	return &BaseResource[T]{
		name:  name,
		slug:  slug,
		pages: make([]BaseResourcePage[T], 0),
	}
}

func (r *BaseResource[T]) GetPages() []BaseResourcePage[T] {
	return r.pages
}

func (r *BaseResource[T]) GetModel() interface{}                        { return r.model }
func (r *BaseResource[T]) GetName() string                              { return r.name }
func (r *BaseResource[T]) GetSlug() string                              { return r.slug }
func (r *BaseResource[T]) GetIcon() string                              { return r.icon }
func (r *BaseResource[T]) GetTable() table.Table[T]                     { return r.table }
func (r *BaseResource[T]) GetForm() form.BaseResourceForm[T]            { return r.form }
func (r *BaseResource[T]) GetHeaderActions() []action.ConcreteAction[T] { return r.headerActions }

func (r *BaseResource[T]) SetTable(table table.Table[T]) *BaseResource[T] {
	r.table = table
	return r
}

func (r *BaseResource[T]) SetModel(model interface{}) *BaseResource[T] {
	r.model = model
	return r
}

func (r *BaseResource[T]) SetForm(form form.BaseResourceForm[T]) *BaseResource[T] {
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

func (r *BaseResource[T]) HasOneSearchableField() bool {
	for _, columm := range r.table.GetColumns().Values() {
		if columm.GetSearchable() {
			return true
		}
	}
	return false
}

func (r *BaseResource[T]) SetPages(pages ...BaseResourcePage[T]) *BaseResource[T] {
	r.pages = pages
	return r
}
