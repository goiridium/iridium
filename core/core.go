package core

import (
	"context"
	"github.com/a-h/templ"
	"iridium/view/components/fields"
)

type Resource interface {
	GetModel() interface{}
	GetName() string
	GetSlug() string
	GetIcon() string
	GetColumns() []Column
	GetForm() Form
	GetHeaderActions() []Action
	GetTableActions() []Action
	GetBulkActions() []Action
	CanCreate() bool
	CanEdit() bool
	CanDelete() bool
	CanView() bool
}

// Page defines different page types
type Page interface {
	Render(ctx context.Context) templ.Component
	GetTitle() string
	GetResource() Resource
}

// Column defines table column interface
type Column interface {
	GetKey() string
	GetLabel() string
	GetSortable() bool
	GetSearchable() bool
	Render(data interface{}) templ.Component
	GetWidth() string
}

// Form defines form interface
type Form interface {
	// GetFields() []Field
	GetSchema() []fields.Field
	// Validate(data map[string]interface{}) error
	// GetColumns() int // For form layout
}

// Field defines form field interface
//type Field interface {
//	GetKey() string
//	GetLabel() string
//	GetType() string
//	GetRequired() bool
//	GetValidationRules() []string
//	GetDefaultValue() interface{}
//	GetOptions() map[string]interface{} // For selects, etc.
//	Render(value interface{}) templ.Component
//}

// Action defines action interface (buttons, links, etc.)
type Action interface {
	GetLabel() string
	GetIcon() string
	GetUrl() string
	GetAction() string       // JavaScript action or HTTP action
	GetMethod() string       // GET, POST, DELETE, etc.
	GetConfirmation() string // Confirmation message
	GetColor() string        // primary, secondary, danger, etc.
	RequiresConfirmation() bool
	IsVisible(data interface{}) bool
	Render() templ.Component
}

// Repository defines data access interface
type Repository interface {
	GetAll(filters map[string]interface{}) ([]interface{}, error)
	GetById(id interface{}) (interface{}, error)
	Create(data map[string]interface{}) (interface{}, error)
	Update(id interface{}, data map[string]interface{}) (interface{}, error)
	Delete(id interface{}) error
	GetCount(filters map[string]interface{}) (int, error)
}
