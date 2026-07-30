package field

import (
	"reflect"

	"github.com/a-h/templ"
	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/tools"

	"github.com/iridiumgo/iridium/core"
)

// IFieldStateCodec lets a field control how its browser state is converted to
// typed values without changing the raw value kept in form data.
type IFieldStateCodec[T core.Model] interface {
	SupportsStateType(target reflect.Type) bool
	ParseState(state []string, ctx *ctxForm.Field[T], target reflect.Type) (any, error)
	SerializeState(value any, ctx *ctxForm.Field[T]) ([]string, error)
	StateForDisplay(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	StateForModel(state []string, ctx *ctxForm.Field[T]) ([]string, error)
}

// IFieldModelStateNormalizer removes browser-only state before model hydration.
type IFieldModelStateNormalizer[T core.Model] interface {
	NormalizeStateForModel(state []string, ctx *ctxForm.Field[T]) ([]string, error)
}

// IFieldResolvable is the minimal contract every form field implements
// for naming and addressing.
type IFieldResolvable[T core.Model] interface {
	GetID() string
	GetName() string
	GetDataPathStr() string
	GetTreePathStr() string
	IGetDefaultValue() []string
	ISetParentLayout(layout *BaseFormFieldLayoutResolvable[T])
	ISetDataPath(path string)
	ISetTreePath(path string)
}

type IFormFieldResolvable[T core.Model] interface {
	IFormFieldHooksResolvable[T]
	ICopiableField[T]
	IFieldResolvable[T]
	GetActionable() *traits2.Actionable
	Resolve(context *ctxForm.Field[T]) IField
	ISetFormRoute(fn routes.SlugResolver)
	IDisable()
	ISetModelDriver(driver tools.Resolvable[*ctxDriver.Resolve, driver.IDriver[T]])
	CanRunLiveCallback(context *ctxForm.Field[T]) bool
	GetFieldRelationship() map[string]any
}

type IFormFieldHooksResolvable[T core.Model] interface {
	GetFormatStateUsing() func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	GetMutateStateBeforeValidate() func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	GetMutateStateBeforeFill() func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	GetAfterStateUpdated() func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
}

type IFormFieldLayoutResolvable[T core.Model] interface {
	IFormFieldResolvable[T]
	GetFields(ctx *ctxForm.FormSubmit[T]) []IFormFieldResolvable[T]
	GetFieldMap(ctx *ctxForm.FormSubmit[T]) map[string]IFormFieldResolvable[T]
}

type IFormFieldRepeaterResolvable[T core.Model] interface {
	IFormFieldResolvable[T]
	GetCount() int
}

// IDataShapingLayout marks layouts that reshape the data path of their
// descendants (e.g. a repeater, whose cards inject a "<Name>[<i>]" segment
// into every child's gorilla-shaped HTML form name).  Presentational
// layouts (FormFieldSet, FormCard, FormTabs, FormGrid, FormWizard, …)
// are transparent to the data path and do NOT implement this interface.
//
// Data-shaping layouts cannot currently be nested inside a repeater's
// Schema because their card-stamping closure captures the original
// instance and would produce stale parent chains (and therefore wrong
// data paths) when the repeater deep-copies the template tree for each
// card.  Presentational layouts are safe to nest because they contribute
// nothing to the data path.
type IDataShapingLayout interface {
	IsDataShapingLayout()
}

// FormIdentifierFor returns the canonical flat-form lookup key for a
// resolvable field.  It uses the gorilla-shaped data path for leaf fields
// and data-shaping layouts, and the tree path for presentational layouts
// (which are data-transparent and would otherwise shadow their parent's
// key when nested inside a data-shaping layout like a repeater card).
//
// Every site that keys into FlatForm, SchemaMap, or the form definition's
// FieldsMap should call this so the browser's live-update targets and the
// server's index stay in lockstep.
func FormIdentifierFor[T core.Model](f IFormFieldResolvable[T]) string {
	if _, isDataShaping := f.(IDataShapingLayout); !isDataShaping {
		if _, isLayout := f.(IFormFieldLayoutResolvable[T]); isLayout {
			return f.GetTreePathStr()
		}
	}
	if dataPath := f.GetDataPathStr(); dataPath != "" {
		return dataPath
	}
	return f.GetTreePathStr()
}

// IField is a concrete variant of a form field
type IField interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
	SetColumnSpan(columnSpan map[string]int)
	GetDefaultValue() []string
	SetDefaultValue(defaultValue []string) *BaseFieldConcrete
	SetDisabled(disabled bool) *BaseFieldConcrete
	IsDisabled() bool
	IsReadOnly() bool
	IsDehydrated() bool
	GetLabel() string
	GetName() string
	GetID() string
	GetValue() []string
	// GetFormName returns the gorilla-shaped data path used as the HTML
	// <input name=…> attribute for ordinary fields.  Empty for
	// presentational layouts and the repeater itself (which contribute
	// nothing to the data path).
	GetFormName() string
	// GetTreePath returns the tree-unique identifier (every layout
	// contributes its segment).  Always non-empty.
	GetTreePath() string
	// GetFormIdentifier returns the canonical lookup key for this
	// field in the form's flat map — data path when non-empty, tree
	// path otherwise.  Use this anywhere you need a stable handle that
	// matches the server-side FlatForm key (e.g. the repeater's hidden
	// live-update input's name attribute).
	GetFormIdentifier() string
	SetValue(value []string)
	HasFailedValidation() bool
	GetValidationMessages() []string
	ShouldHideRequired() bool
	GetAttributes() templ.Attributes
	GenerateImplicitRules() []rules.IRule
	IsHidden() bool
}

type IFieldFileUpload[T core.Model] interface {
	IFormFieldResolvable[T]
	GetFilePondDriver() files.FilePondDriver
}

type IFormLayout interface {
	IField
	GetFields() []IField
	GetFieldMap() map[string]IField
	SetFields(fields []IField)
	SetFieldMap(fieldsMap map[string]IField)
	// GetGridColumns returns the column map this layout subdivides its direct
	// children into, used to constrain child column spans (incl. resolving
	// ColumnSpanFull) against the layout's own grid.
	GetGridColumns() map[string]int
}

// Other
type ICopiableField[T core.Model] interface {
	Copy() IFormFieldResolvable[T]
}
