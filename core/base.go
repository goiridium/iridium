package core

import (
	"github.com/a-h/templ"
	"strings"
)

type BaseResource struct {
	model         interface{}
	name          string
	slug          string
	icon          string
	columns       []Column
	form          Form
	headerActions []Action
	tableActions  []Action
	bulkActions   []Action
	repository    Repository
	canCreate     bool
	canEdit       bool
	canDelete     bool
	canView       bool
}

func NewResource(model interface{}, name string) *BaseResource {
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	return &BaseResource{
		model:     model,
		name:      name,
		slug:      slug,
		canCreate: true,
		canEdit:   true,
		canDelete: true,
		canView:   true,
	}
}

func (r *BaseResource) GetModel() interface{}      { return r.model }
func (r *BaseResource) GetName() string            { return r.name }
func (r *BaseResource) GetSlug() string            { return r.slug }
func (r *BaseResource) GetIcon() string            { return r.icon }
func (r *BaseResource) GetColumns() []Column       { return r.columns }
func (r *BaseResource) GetForm() Form              { return r.form }
func (r *BaseResource) GetHeaderActions() []Action { return r.headerActions }
func (r *BaseResource) GetTableActions() []Action  { return r.tableActions }
func (r *BaseResource) GetBulkActions() []Action   { return r.bulkActions }
func (r *BaseResource) CanCreate() bool            { return r.canCreate }
func (r *BaseResource) CanEdit() bool              { return r.canEdit }
func (r *BaseResource) CanDelete() bool            { return r.canDelete }
func (r *BaseResource) CanView() bool              { return r.canView }

// Builder methods
func (r *BaseResource) SetColumns(columns ...Column) *BaseResource {
	r.columns = columns
	return r
}

func (r *BaseResource) SetForm(form Form) *BaseResource {
	r.form = form
	return r
}

func (r *BaseResource) SetHeaderActions(actions ...Action) *BaseResource {
	r.headerActions = actions
	return r
}

func (r *BaseResource) SetTableActions(actions ...Action) *BaseResource {
	r.tableActions = actions
	return r
}

func (r *BaseResource) SetRepository(repo Repository) *BaseResource {
	r.repository = repo
	return r
}

func (r *BaseResource) SetBulkActions(actions ...Action) *BaseResource {
	r.bulkActions = actions
	return r
}

func (r *BaseResource) SetIcon(icon string) *BaseResource {
	r.icon = icon
	return r
}

// Base Form
type BaseForm struct {
	Schema []Component
}

func (f *BaseForm) GetSchema() []Component {
	return f.Schema
}

// Component interface for form components
type Component interface {
	Component() templ.Component
	//GetType() string
}

// Section component that can contain other components
