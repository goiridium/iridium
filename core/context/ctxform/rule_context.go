package ctxform

import (
	"net/http"
	"reflect"
	"time"

	"github.com/goiridium/iridium/core/context/ctxrules"
)

// RuleContext is a field's context as a rule receives it: a
// ctxrules.ICtxRule, whose methods take a path in the form as a string and
// read text. A field's own Get and Set are generic over the value's type,
// and Go's generic methods can't answer an interface, so validation hands
// rules this view of the field instead. It isn't generic, so every model
// shares its code.
//
// A field callback that calls a ctxrules helper gives it ctx.Rule(); code
// that gets a rule's context back as the field's uses FieldFrom.
type RuleContext struct {
	field ruleField
}

// ruleField is what a RuleContext reads from the field: the string forms of
// its accessors, and the methods rules look for by interface. Every Field[M]
// answers it.
type ruleField interface {
	get(path string, validate bool) (string, error)
	getArr(path string, validate bool) ([]string, error)
	getValue(path string, typ reflect.Type, validate bool) (any, error)
	pathOf(dataPath string) (string, error)
	fieldLabel(path string) (string, bool)
	setArr(path string, value []string) error
	WillValidate() bool
	GetRequest() *http.Request
	ValidationMessage(key string) (string, bool)
	ParseDateTimeState(value string) (time.Time, error)
	FormatDateTimeState(value time.Time) (string, error)
	ShouldValidateLockedFields() bool
	PendingFailures() []string
}

// Rule returns the field's context as a rule receives it.
func (ctx *Field[M]) Rule() *RuleContext {
	return &RuleContext{field: ctx}
}

// FieldFrom returns the field context a rule's context was made from, and
// false when it wasn't made from a field of a form over M.
func FieldFrom[M any](ctx ctxrules.ICtxRule) (*Field[M], bool) {
	rule, ok := ctx.(*RuleContext)
	if !ok || rule == nil {
		return nil, false
	}
	field, ok := rule.field.(*Field[M])
	return field, ok
}

// Field returns the field context the rule's context was made from, a
// *Field[M], as any.
func (r *RuleContext) Field() any {
	return r.field
}

// ctxrules.ICtxRule //

func (r *RuleContext) Get(path string) (string, error)         { return r.field.get(path, true) }
func (r *RuleContext) GetArr(path string) ([]string, error)    { return r.field.getArr(path, true) }
func (r *RuleContext) GetRaw(path string) (string, error)      { return r.field.get(path, false) }
func (r *RuleContext) GetRawArr(path string) ([]string, error) { return r.field.getArr(path, false) }
func (r *RuleContext) WillValidate() bool                      { return r.field.WillValidate() }
func (r *RuleContext) GetRequest() *http.Request               { return r.field.GetRequest() }

// The interfaces rules look for //

// GetValue answers ctxrules.IValueReader.
func (r *RuleContext) GetValue(path string, typ reflect.Type) (any, error) {
	return r.field.getValue(path, typ, true)
}

// PathOf answers ctxrules.IPathFinder.
func (r *RuleContext) PathOf(dataPath string) (string, error) { return r.field.pathOf(dataPath) }

// FieldLabel answers ctxrules.IFieldLabeler.
func (r *RuleContext) FieldLabel(path string) (string, bool) { return r.field.fieldLabel(path) }

// ValidationMessage answers ctxrules.IValidationMessages.
func (r *RuleContext) ValidationMessage(key string) (string, bool) {
	return r.field.ValidationMessage(key)
}

// ParseDateTimeState answers ctxrules.IDateTimeStateParser.
func (r *RuleContext) ParseDateTimeState(value string) (time.Time, error) {
	return r.field.ParseDateTimeState(value)
}

// FormatDateTimeState answers ctxrules.IDateTimeStateFormatter.
func (r *RuleContext) FormatDateTimeState(value time.Time) (string, error) {
	return r.field.FormatDateTimeState(value)
}

// ShouldValidateLockedFields reports whether a locked field keeps its rules.
func (r *RuleContext) ShouldValidateLockedFields() bool {
	return r.field.ShouldValidateLockedFields()
}

// PendingFailures returns the messages the field's callbacks recorded with
// Fail.
func (r *RuleContext) PendingFailures() []string { return r.field.PendingFailures() }

// SetArr sets every value of the field at path, for code every model shares,
// which can't call the field's generic Set.
func (r *RuleContext) SetArr(path string, value []string) error { return r.field.setArr(path, value) }

var (
	_ ctxrules.ICtxRule                = (*RuleContext)(nil)
	_ ctxrules.IValueReader            = (*RuleContext)(nil)
	_ ctxrules.IPathFinder             = (*RuleContext)(nil)
	_ ctxrules.IFieldLabeler           = (*RuleContext)(nil)
	_ ctxrules.IValidationMessages     = (*RuleContext)(nil)
	_ ctxrules.IDateTimeStateParser    = (*RuleContext)(nil)
	_ ctxrules.IDateTimeStateFormatter = (*RuleContext)(nil)
)
