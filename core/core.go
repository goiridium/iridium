package core

import (
	"github.com/a-h/templ"
)

type ResourceInterface interface {
	GetModel() interface{}
	GetName() string
	GetSlug() string
	GetIcon() string
	CanCreate() bool
	CanEdit() bool
	CanDelete() bool
	CanView() bool
}

type Resource[T any] interface {
	ResourceInterface
	GetColumns() []Column
	GetForm() Form[T]
	GetHeaderActions() []CoreAction[T]
	GetTableActions() []CoreAction[T]
	GetBulkActions() []CoreAction[T]
}

// Page defines different page types
//type Page interface {
//	Render(ctx context.Context) templ.Component
//	GetTitle() string
//	GetResource() Resource
//}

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

// Repository defines data access interface
type Repository interface {
	GetAll(filters map[string]interface{}) ([]interface{}, error)
	GetById(id interface{}) (interface{}, error)
	Create(data map[string]interface{}) (interface{}, error)
	Update(id interface{}, data map[string]interface{}) (interface{}, error)
	Delete(id interface{}) error
	GetCount(filters map[string]interface{}) (int, error)
}
