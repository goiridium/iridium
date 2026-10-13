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

	"github.com/iridiumgo/iridium/core"
)

// IFieldStateCodec lets a field control how its browser state is converted to
// typed values without changing the raw value kept in form data.
type IFieldStateCodec[T core.Model] interface {
	SupportsStateType(target reflect.Type) bool
	ParseState(state []string, ctx *ctxForm.Field[T], target reflect.Type) (any, error)
	SerializeState(value any, ctx *ctxForm.Field[T]) ([]string, error)
	// StateFromBrowser converts the field's rendered browser representation into
	// canonical state. Errors are retained as invalid state by the lifecycle.
	StateFromBrowser(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	// StateFromModel converts persisted model representation into canonical
	// state before it becomes part of a draft.
	StateFromModel(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	StateForDisplay(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	StateForModel(state []string, ctx *ctxForm.Field[T]) ([]string, error)
}

// IFieldValueState is a field whose value has a Go type, the Val of its
// builder (the int of an Integer() input). CheckValueState returns an error
// when state, as the field holds it, can't be read as that type; ctx.Set
// refuses such a value.
type IFieldValueState[T core.Model] interface {
	CheckValueState(state []string, ctx *ctxForm.Field[T]) error
}

// IFieldStateDescriptor gives the checkpoint contract a stable codec identity.
// Fields without a specialised codec use the built-in string descriptor.
type IFieldStateDescriptor interface {
	StateCodecID() string
	StateCodecVersion() string
}

// IFieldStateParameters exposes the small amount of presentation context a
// codec needs to decode a previous browser render. It must not contain field
// values or secrets.
type IFieldStateParameters[T core.Model] interface {
	StateCodecParameters(ctx *ctxForm.Field[T]) map[string]string
}

// IFieldStateRetention exposes the resolved policy for keeping a field value
// in the encrypted draft. A non-retained field can still be validated and
// consumed during its current request.
type IFieldStateRetention interface {
	RetainsState() bool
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
	GetDataPath() string
	GetTreePath() string
	GetDefaultValue() []string
	SetParentLayout(layout *BaseFormFieldLayoutResolvable[T])
	SetDataPath(path string)
	SetTreePath(path string)
}

type IFormFieldResolvable[T core.Model] interface {
	IFormFieldHooksResolvable[T]
	ICopiableField[T]
	IFieldResolvable[T]
	GetActionable() *traits2.Actionable
	Resolve(context *ctxForm.Field[T]) IField
	SetFormRoute(fn routes.SlugResolver)
	Disable()
	SetModelDriver(driver driver.Resolvable[*ctxDriver.Resolve, T])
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
			return f.GetTreePath()
		}
	}
	if dataPath := f.GetDataPath(); dataPath != "" {
		return dataPath
	}
	return f.GetTreePath()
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

// IRepeaterStateLayout exposes only the metadata needed by the form-state
// transport. Repeater implementations keep model paths numeric for the
// existing decoder, while this contract carries the stable item identities
// used by browser structural commands.
type IRepeaterStateLayout interface {
	IFormLayout
	IsRepeaterStateLayout()
	RepeaterStatePath() string
	RepeaterStateItemIDs() []string
	SetRepeaterStateItemIDs([]string)
	RepeaterStateCanAdd() bool
	RepeaterStateCanRemove() bool
	RepeaterStateCanDuplicate() bool
	RepeaterStateCanReorder() bool
	RepeaterStateMinCount() int
	RepeaterStateMaxCount() int
}

// Other
type ICopiableField[T core.Model] interface {
	Copy() IFormFieldResolvable[T]
}
