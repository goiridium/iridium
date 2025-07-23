package resource

import (
	"iridium/core/action"
	"iridium/core/form"
	"iridium/core/table"
	"strings"
)

type ResourceInterface interface {
	GetModel() interface{}
	GetName() string
	GetSlug() string
	GetIcon() string
	//CanCreate() bool
	//CanEdit() bool
	//CanDelete() bool
	//CanView() bool
}

type ResourcePageProvider[T any] interface {
	GetPages() []ResourcePage[T]
}

type Resource[T any] interface {
	ResourceInterface
	GetTable() table.Table[T]
	GetForm() form.BaseForm[T]
	GetHeaderActions() []action.CoreAction[T]
	GetPages() []ResourcePage[T]
	//GetTableActions() []CoreAction[T]
	//GetBulkActions() []CoreAction[T]
	HasOneSearchableField() bool
}

type BaseResource[T any] struct {
	model         interface{}
	name          string
	slug          string
	icon          string
	table         table.Table[T]
	form          form.BaseForm[T]
	headerActions []action.CoreAction[T]
	pages         []ResourcePage[T]
}

func NewResource[T any](name string) *BaseResource[T] {
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	return &BaseResource[T]{
		name:  name,
		slug:  slug,
		pages: make([]ResourcePage[T], 0),
	}
}

func (r *BaseResource[T]) GetPages() []ResourcePage[T] {
	return r.pages
}

func (r *BaseResource[T]) GetModel() interface{}                    { return r.model }
func (r *BaseResource[T]) GetName() string                          { return r.name }
func (r *BaseResource[T]) GetSlug() string                          { return r.slug }
func (r *BaseResource[T]) GetIcon() string                          { return r.icon }
func (r *BaseResource[T]) GetTable() table.Table[T]                 { return r.table }
func (r *BaseResource[T]) GetForm() form.BaseForm[T]                { return r.form }
func (r *BaseResource[T]) GetHeaderActions() []action.CoreAction[T] { return r.headerActions }

func (r *BaseResource[T]) SetTable(table table.Table[T]) *BaseResource[T] {
	r.table = table
	return r
}

func (r *BaseResource[T]) SetModel(model interface{}) *BaseResource[T] {
	r.model = model
	return r
}

func (r *BaseResource[T]) SetForm(form form.BaseForm[T]) *BaseResource[T] {
	r.form = form
	return r
}

func (r *BaseResource[T]) SetHeaderActions(actions ...action.CoreAction[T]) *BaseResource[T] {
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

func (r *BaseResource[T]) SetPages(pages ...ResourcePage[T]) *BaseResource[T] {
	r.pages = pages
	return r
}
