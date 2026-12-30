package rules

var GeneralRules = map[string]string{
	"Rules":           Rules,
	"RulesFn":         RulesFn,
	"ValidateFn":      ValidateFn,
	"Required":        Required,
	"RequiredFn":      RequiredFn,
	"Prohibited":      Prohibited,
	"Prohibits":       Prohibits,
	"Same":            Same,
	"In":              In,
	"NotIn":           NotIn,
	"NoImplicitRules": NoImplicitRules,
	"MaxLength":       MaxLength,
	"MinLength":       MinLength,
	"ExactLength":     ExactLength,
	"LengthBetween":   LengthBetween,
	"Single":          Single,
	"Is":              Is,
	"Unique":          Unique,
}

var Rules = `
// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *{{.Name}}Resolvable[T]) Rules(fns ...*rules.Rule) *{{.Name}}Resolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, fns...)
	return r
}
`

var ValidateFn = `
// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user.
func (ir *{{.Name}}Resolvable[T]) ValidateFn(fn rules.CustomValidationCallback[T]) *{{.Name}}Resolvable[T] {
	ir.CustomValidationRulesArr = append(ir.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}
`

var Unique = `
// Unique fails when another record has this field's value ("This value is
// already taken"). The form's driver looks for one on every save, and when a
// live update brings a new value. The record being edited and an empty value
// don't count. Text is compared as the driver compares it: SQLite and Postgres
// tell upper and lower case apart, MySQL usually doesn't.
//
// It tells the user, but can't promise: two people may save one value at the
// same time, and a record outside the driver's scope (another tenant's, a
// deleted one) isn't seen. Keep the column's unique index, whose refusal shows
// the general error.
//
// The field must be a column of the form's model holding one text, number or
// bool, and the form needs a driver; otherwise the app doesn't start.
func (r *{{.Name}}Resolvable[T]) Unique() *{{.Name}}Resolvable[T] {
	r.FieldNode().SetUnique()
	r.CustomValidationRulesArr = append(r.CustomValidationRulesArr, rules.Unique[T]())
	return r
}
`

var Required = `
// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label. Required(false) leaves the
// field optional, dropping the rule an earlier Required added.
func (r *{{.Name}}Resolvable[T]) Required(on ...bool) *{{.Name}}Resolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.RequiredBool, false)
		r.ValidationRulesArr = rules.WithoutRequired(r.ValidationRulesArr)
		return r
	}
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}
`

// RequiredFn dynamically determines whether the field is required per request. The callback
// drives both the validation rule AND the field's RequiredBool resolvable, so the asterisk
// is correct at render time and the value is enforced on submit.
var RequiredFn = `
// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *{{.Name}}Resolvable[T]) RequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("RequiredFn", fn), rules.Required()))
	return r
}
`

var Prohibited = `
// Prohibited fails if any non-empty value is submitted for this field.
func (r *{{.Name}}Resolvable[T]) Prohibited() *{{.Name}}Resolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *{{.Name}}Resolvable[T]) ProhibitedFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ProhibitedFn", fn), rules.Prohibited()))
	return r
}
`

var Prohibits = `
// Prohibits fails if this field has a value and the named other field also has a value.
func (r *{{.Name}}Resolvable[T]) Prohibits(other string) *{{.Name}}Resolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *{{.Name}}Resolvable[T]) ProhibitsFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *{{.Name}}Resolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string]("ProhibitsFn", fn)))
	return r
}
`

var Same = `
// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *{{.Name}}Resolvable[T]) Same(other string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *{{.Name}}Resolvable[T]) SameFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string]("SameFn", fn)))
	return ir
}
`

var In = `
// In fails if any non-empty value is not in the allowed set.
func (ir *{{.Name}}Resolvable[T]) In(allowed ...string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *{{.Name}}Resolvable[T]) InFn(fn func(ctx *ctxform.Field[T]) (allowed []string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string]("InFn", fn)))
	return ir
}
`

var NotIn = `
// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *{{.Name}}Resolvable[T]) NotIn(disallowed ...string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *{{.Name}}Resolvable[T]) NotInFn(fn func(ctx *ctxform.Field[T]) (disallowed []string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string]("NotInFn", fn)))
	return ir
}
`

// RulesFn computes the entire rule set for the field at validation time from a
// callback — the dynamic counterpart of Rules(...). The returned rules are run
// and aggregated; a Required rule surfaced here still marks the field required.
var RulesFn = `
// RulesFn adds rules computed for each request, run alongside the field's other rules (Required, Rules, ...); it replaces none of them. The dynamic counterpart of Rules(...).
func (r *{{.Name}}Resolvable[T]) RulesFn(fn func(ctx *ctxform.Field[T]) ([]*rules.Rule, error)) *{{.Name}}Resolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule]("RulesFn", fn)))
	return r
}
`

var NoImplicitRules = `
// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *{{.Name}}Resolvable[T]) NoImplicitRules(on ...bool) *{{.Name}}Resolvable[T] {
	ir.ImplicitRulesBool = len(on) > 0 && !on[0]
	return ir
}
`

var MaxLength = `
// MaxLength fails if any non-empty value exceeds length runes.
func (ir *{{.Name}}Resolvable[T]) MaxLength(length int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func (ir *{{.Name}}Resolvable[T]) MaxLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int]("MaxLengthFn", fn)))
	return ir
}
`

var MinLength = `
// MinLength fails if any non-empty value is shorter than length runes.
func (ir *{{.Name}}Resolvable[T]) MinLength(length int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func (ir *{{.Name}}Resolvable[T]) MinLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int]("MinLengthFn", fn)))
	return ir
}
`

var ExactLength = `
// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *{{.Name}}Resolvable[T]) ExactLength(length int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *{{.Name}}Resolvable[T]) ExactLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int]("ExactLengthFn", fn)))
	return ir
}
`

var LengthBetween = `
// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *{{.Name}}Resolvable[T]) LengthBetween(min, max int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *{{.Name}}Resolvable[T]) LengthBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int]("LengthBetweenFn", fn)))
	return ir
}
`

var Single = `
// Single fails if more than one value is provided.
func (ir *{{.Name}}Resolvable[T]) Single() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) SingleFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("SingleFn", fn), rules.Single()))
	return ir
}
`

var Is = `
// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *{{.Name}}Resolvable[T]) Is(expected []string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *{{.Name}}Resolvable[T]) IsFn(fn func(ctx *ctxform.Field[T]) (expected []string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string]("IsFn", fn)))
	return ir
}
`
