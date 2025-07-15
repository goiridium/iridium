package core

import (
	"strings"
)

type BaseResource[T any] struct {
	model         interface{}
	name          string
	slug          string
	icon          string
	table         Table[T]
	form          Form[T]
	headerActions []CoreAction[T]
	tableActions  []CoreAction[T]
	bulkActions   []CoreAction[T]
	repository    Repository
	canCreate     bool
	canEdit       bool
	canDelete     bool
	canView       bool
}

func NewResource[T any](name string) *BaseResource[T] {
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	return &BaseResource[T]{
		name:      name,
		slug:      slug,
		canCreate: true,
		canEdit:   true,
		canDelete: true,
		canView:   true,
	}
}

func (r *BaseResource[T]) GetModel() interface{}             { return r.model }
func (r *BaseResource[T]) GetName() string                   { return r.name }
func (r *BaseResource[T]) GetSlug() string                   { return r.slug }
func (r *BaseResource[T]) GetIcon() string                   { return r.icon }
func (r *BaseResource[T]) GetTable() Table[T]                { return r.table }
func (r *BaseResource[T]) GetForm() Form[T]                  { return r.form }
func (r *BaseResource[T]) GetHeaderActions() []CoreAction[T] { return r.headerActions }
func (r *BaseResource[T]) GetTableActions() []CoreAction[T]  { return r.tableActions }
func (r *BaseResource[T]) GetBulkActions() []CoreAction[T]   { return r.bulkActions }
func (r *BaseResource[T]) CanCreate() bool                   { return r.canCreate }
func (r *BaseResource[T]) CanEdit() bool                     { return r.canEdit }
func (r *BaseResource[T]) CanDelete() bool                   { return r.canDelete }
func (r *BaseResource[T]) CanView() bool                     { return r.canView }

func (r *BaseResource[T]) SetTable(table Table[T]) *BaseResource[T] {
	r.table = table
	return r
}

func (r *BaseResource[T]) SetModel(model interface{}) *BaseResource[T] {
	r.model = model
	return r
}

func (r *BaseResource[T]) SetForm(form Form[T]) *BaseResource[T] {
	r.form = form
	return r
}

func (r *BaseResource[T]) SetHeaderActions(actions ...CoreAction[T]) *BaseResource[T] {
	r.headerActions = actions
	return r
}

func (r *BaseResource[T]) SetTableActions(actions ...CoreAction[T]) *BaseResource[T] {
	r.tableActions = actions
	return r
}

func (r *BaseResource[T]) SetRepository(repo Repository) *BaseResource[T] {
	r.repository = repo
	return r
}

func (r *BaseResource[T]) SetBulkActions(actions ...CoreAction[T]) *BaseResource[T] {
	r.bulkActions = actions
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
