package field

import (
	"github.com/a-h/templ"
	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/core"
)

// Resolvable
type IFieldResolvable[T core.Model] interface {
	GetId() string
	GetName() string
	GetFormPathNameStr() string
	IGetDefaultValue() []string
	ISetParentLayout(layout *BaseFormFieldLayoutResolvable[T])
}

type IFormFieldResolvable[T core.Model] interface {
	IFormFieldHooksResolvable[T]
	ICopiableField[T]
	IFieldResolvable[T]
	GetActionable() *traits2.Actionable
	Resolve(context *ctxPage.Field[T]) IFormField
	ISetFormRoute(fn routes.SlugResolver)
	ISetNestedPrefixKey(prefix string)
	ISetRelationshipPrefixKey(prefix string)
	IDisable()
	ISetModelDriver(driver driver.IDriver[T])
	CanRunLiveCallback(context *ctxPage.Field[T]) bool
}

type IFormFieldHooksResolvable[T core.Model] interface {
	GetMutateStateBeforeValidate() func(state []string, ctx *ctxPage.Field[T]) ([]string, error)
	GetMutateStateBeforeFill() func(state []string, ctx *ctxPage.Field[T]) ([]string, error)
	GetAfterStateUpdated() func(state []string, ctx *ctxPage.Field[T]) ([]string, error)
}

type IFormFieldLayoutResolvable[T core.Model] interface {
	IFormFieldResolvable[T]
	GetFields(ctx *ctxPage.FormSubmit[T]) []IFormFieldResolvable[T]
	GetFieldMap(ctx *ctxPage.FormSubmit[T]) map[string]IFormFieldResolvable[T]
}

type IFormFieldRepeaterResolvable[T core.Model] interface {
	IFormFieldResolvable[T]
	GetCount() int
}

// Concrete
type IField interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
	SetColumnSpan(columnSpan map[string]int)
	GetDefaultValue() []string
	SetDefaultValue(defaultValue []string) *BaseFieldConcrete
	SetDisabled(disabled bool) *BaseFieldConcrete
	IsDisabled() bool
	IsReadOnly() bool
	GetLabel() string
	GetName() string
	GetId() string
	GetValue() []string
	GetFormName() string
	SetValue(value []string)
	HasFailedValidation() bool
	GetValidationMessages() []string
	GetAttributes() templ.Attributes
	GenerateImplicitRules() []rules.IRule
	IsHidden() bool
}

type IFieldFileUpload[T core.Model] interface {
	IFormFieldResolvable[T]
	GetFilePondDriver() files.FilePondDriver
}

type IFormField interface {
	IField
}

type IFormLayout interface {
	IField
	GetFields() []IFormField
	GetFieldMap() map[string]IFormField
	SetFields(fields []IFormField)
	SetFieldMap(fieldsMap map[string]IFormField)
}

// Other
type ICopiableField[T core.Model] interface {
	Copy() IFormFieldResolvable[T]
}

type FormResolutionResult struct {
	Fields              []IField
	FieldsMap           map[string]IFormField
	AllValidationPassed bool
	// TouchedFields keeps track of which fields where touched during the form resolution by
	// Iridium itself. Meaning fields along an AfterStateUpdated chain that were not directly interacted with by the user.
	// These then must be added to the list of touched fields by the user and Iridium before rendering out the final form.
	TouchedFields collections.Set[string]
}

func (frr *FormResolutionResult) GetValidFields() collections.Set[string] {
	set := collections.SetOf[string]()
	for key, field := range frr.FieldsMap {
		if !field.IsDisabled() && !field.IsHidden() && !field.HasFailedValidation() && !field.IsReadOnly() {
			set.Add(key)
		}
	}
	return set
}
