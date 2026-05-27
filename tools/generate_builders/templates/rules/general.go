package rules

var GeneralRules = map[string]string{
	"Rules":           Rules,
	"RulesFn":         RulesFn,
	"CustomRules":     CustomRules,
	"CustomArrRules":  CustomArrRules,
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
}

var Rules = `
// Rules sets a list of validation rules to run against this field's value.
func (r *{{.Name}}Resolvable[T,Val]) Rules(fns ...*rules.Rule) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = fns
	return r
}
`

var CustomRules = `
// CustomRules adds typed callbacks that run as validation rules against this field.
func (ir *{{.Name}}Resolvable[T,Val]) CustomRules(rs ...rules.CustomValidationCallback[T]) *{{.Name}}Resolvable[T,Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}
`

var CustomArrRules = `
// CustomArrRules adds typed callbacks that receive the full value slice during validation.
func (ir *{{.Name}}Resolvable[T,Val]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *{{.Name}}Resolvable[T,Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}
`

var Required = `
// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label.
func (r *{{.Name}}Resolvable[T,Val]) Required() *{{.Name}}Resolvable[T,Val] {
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
func (r *{{.Name}}Resolvable[T,Val]) RequiredFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Required()))
	return r
}
`

var Prohibited = `
// Prohibited fails if any non-empty value is submitted for this field.
func (r *{{.Name}}Resolvable[T,Val]) Prohibited() *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *{{.Name}}Resolvable[T,Val]) ProhibitedFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Prohibited()))
	return r
}
`

var Prohibits = `
// Prohibits fails if this field has a value and the named other field also has a value.
func (r *{{.Name}}Resolvable[T,Val]) Prohibits(other string) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *{{.Name}}Resolvable[T,Val]) ProhibitsFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return r
}
`

var Same = `
// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *{{.Name}}Resolvable[T,Val]) Same(other string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *{{.Name}}Resolvable[T,Val]) SameFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}
`

var In = `
// In fails if any non-empty value is not in the allowed set.
func (ir *{{.Name}}Resolvable[T,Val]) In(allowed ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *{{.Name}}Resolvable[T,Val]) InFn(fn func(ctx *ctxForm.Field[T]) (allowed []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

var NotIn = `
// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *{{.Name}}Resolvable[T,Val]) NotIn(disallowed ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *{{.Name}}Resolvable[T,Val]) NotInFn(fn func(ctx *ctxForm.Field[T]) (disallowed []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

// RulesFn computes the entire rule set for the field at validation time from a
// callback — the dynamic counterpart of Rules(...). The returned rules are run
// and aggregated; a Required rule surfaced here still marks the field required.
var RulesFn = `
// RulesFn computes this field's full rule set per request — the dynamic counterpart of Rules(...).
func (r *{{.Name}}Resolvable[T,Val]) RulesFn(fn func(ctx *ctxForm.Field[T]) []*rules.Rule) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule](fn)))
	return r
}
`

var NoImplicitRules = `
// NoImplicitRules disables any automatically-applied validation rules for this field.
func (ir *{{.Name}}Resolvable[T,Val]) NoImplicitRules() *{{.Name}}Resolvable[T,Val] {
	ir.ImplicitRulesBool = false
	return ir
}
`

var MaxLength = `
// MaxLength fails if any non-empty value exceeds length runes.
func (ir *{{.Name}}Resolvable[T,Val]) MaxLength(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func (ir *{{.Name}}Resolvable[T,Val]) MaxLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var MinLength = `
// MinLength fails if any non-empty value is shorter than length runes.
func (ir *{{.Name}}Resolvable[T,Val]) MinLength(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func (ir *{{.Name}}Resolvable[T,Val]) MinLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var ExactLength = `
// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *{{.Name}}Resolvable[T,Val]) ExactLength(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *{{.Name}}Resolvable[T,Val]) ExactLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var LengthBetween = `
// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *{{.Name}}Resolvable[T,Val]) LengthBetween(min, max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *{{.Name}}Resolvable[T,Val]) LengthBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}
`

var Single = `
// Single fails if more than one value is provided.
func (ir *{{.Name}}Resolvable[T,Val]) Single() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *{{.Name}}Resolvable[T,Val]) SingleFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Single()))
	return ir
}
`

var Is = `
// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *{{.Name}}Resolvable[T,Val]) Is(expected []string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *{{.Name}}Resolvable[T,Val]) IsFn(fn func(ctx *ctxForm.Field[T]) (expected []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`
