package core

import (
	"context"
	"github.com/a-h/templ"
)

// Field component
type FormField struct {
	key          string
	label        string
	fieldType    string
	required     bool
	placeholder  string
	defaultValue interface{}
	options      map[string]interface{}
	validation   []string
	width        string
	helpText     string
}

func NewField(key, label, fieldType string) *FormField {
	return &FormField{
		key:       key,
		label:     label,
		fieldType: fieldType,
		width:     "full",
	}
}

func (f *FormField) Required(required bool) *FormField {
	f.required = required
	return f
}

func (f *FormField) Placeholder(placeholder string) *FormField {
	f.placeholder = placeholder
	return f
}

func (f *FormField) DefaultValue(value interface{}) *FormField {
	f.defaultValue = value
	return f
}

func (f *FormField) Options(options map[string]interface{}) *FormField {
	f.options = options
	return f
}

func (f *FormField) Width(width string) *FormField {
	f.width = width
	return f
}

func (f *FormField) HelpText(text string) *FormField {
	f.helpText = text
	return f
}

func (f *FormField) GetType() string {
	return "field"
}

func (f *FormField) GetKey() string {
	return f.key
}

func (f *FormField) GetLabel() string {
	return f.label
}

func (f *FormField) GetFieldType() string {
	return f.fieldType
}

func (f *FormField) GetRequired() bool {
	return f.required
}

func (f *FormField) GetPlaceholder() string {
	return f.placeholder
}

func (f *FormField) GetDefaultValue() interface{} {
	return f.defaultValue
}

func (f *FormField) GetOptions() map[string]interface{} {
	return f.options
}

func (f *FormField) GetWidth() string {
	return f.width
}

func (f *FormField) GetHelpText() string {
	return f.helpText
}

func (f *FormField) Render(ctx context.Context) templ.Component {
	return FieldComponent(*f)
}
