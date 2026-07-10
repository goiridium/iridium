package bfield

import "github.com/a-h/templ"

type IFieldBlock interface {
	GetID() string
	GetName() string
	GetValue() []string
	GetSingleValue() string
	GetDefaultValue() []string
	GetSingleDefaultValue() string
	GetLabel() string
	GetValidationMessages() []string
	IsRequired() bool
	ShouldHideRequired() bool
	IsReadOnly() bool
	IsDisabled() bool
	IsInline() bool
	GetAttributes() templ.Attributes
	GetTooltip() string
	GetDescription() string
}
