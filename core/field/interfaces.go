package field

import (
	"reflect"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/rules"

	"github.com/goiridium/iridium/core"
)

// IFieldStateCodec lets a field control how its browser state is converted to
// typed values without changing the raw value kept in form data.
type IFieldStateCodec[T core.Model] interface {
	SupportsStateType(target reflect.Type) bool
	ParseState(state []string, ctx *ctxform.Field[T], target reflect.Type) (any, error)
	SerializeState(value any, ctx *ctxform.Field[T]) ([]string, error)
	// StateFromBrowser converts the field's rendered browser representation into
	// canonical state. Errors are retained as invalid state by the lifecycle.
	StateFromBrowser(state []string, ctx *ctxform.Field[T]) ([]string, error)
	// StateFromModel converts persisted model representation into canonical
	// state before it becomes part of a draft.
	StateFromModel(state []string, ctx *ctxform.Field[T]) ([]string, error)
	StateForDisplay(state []string, ctx *ctxform.Field[T]) ([]string, error)
	StateForModel(state []string, ctx *ctxform.Field[T]) ([]string, error)
}

// IFieldValueState is a field whose value has a Go type, the Val of its
// builder (the int of an Integer() input). CheckValueState returns an error
// when state, as the field holds it, can't be read as that type; ctx.Set
// refuses such a value.
type IFieldValueState[T core.Model] interface {
	CheckValueState(state []string, ctx *ctxform.Field[T]) error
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
	StateCodecParameters(ctx *ctxform.Field[T]) map[string]string
}

// IFieldStateRetention exposes the resolved policy for keeping a field value
// in the encrypted draft. A non-retained field can still be validated and
// consumed during its current request.
type IFieldStateRetention interface {
	RetainsState() bool
}

// IFieldModelStateNormalizer removes browser-only state before model hydration.
type IFieldModelStateNormalizer[T core.Model] interface {
	NormalizeStateForModel(state []string, ctx *ctxform.Field[T]) ([]string, error)
}

// IFormFieldResolvable is a form field: a component or a layout. Every
// field embeds BaseFormFieldResolvable, which gives it FieldNode.
//
// Go links a field type's interface methods for every model it is used with,
// so the interface keeps to what a form needs of each field type; the rest of
// a field is in its FieldNode, or reached through FormBase.
type IFormFieldResolvable[T core.Model] interface {
	// FieldNode returns the field's name and its place in its form.
	FieldNode() *FieldNode
	Resolve(context *ctxform.Field[T]) IField
	Copy() IFormFieldResolvable[T]
}

type IFormFieldLayoutResolvable[T core.Model] interface {
	IFormFieldResolvable[T]
	GetFields(ctx *ctxform.FormSubmit[T]) []IFormFieldResolvable[T]
	GetFieldMap(ctx *ctxform.FormSubmit[T]) map[string]IFormFieldResolvable[T]
}

// FormIdentifierFor returns the canonical flat-form lookup key for a
// resolvable field (see FieldNode.FormIdentifier).
func FormIdentifierFor[T core.Model](f IFormFieldResolvable[T]) string {
	return f.FieldNode().FormIdentifier()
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
	GetFilePondDriver(ctx *ctxform.Field[T]) files.FilePondDriver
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
// NoMaxCount is a repeater maximum that sets no limit. A maximum of 0 allows
// no rows.
const NoMaxCount = -1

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
