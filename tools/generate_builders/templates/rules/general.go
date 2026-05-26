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
	"InFn":            InFn,
	"NotIn":           NotIn,
	"NotInFn":         NotInFn,
	"NoImplicitRules": NoImplicitRules,
	"MaxLength":       MaxLength,
	"MinLength":       MinLength,
	"ExactLength":     ExactLength,
	"LengthBetween":   LengthBetween,
}

var Rules = `
// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *{{.Name}}Resolvable[T,Val]) Rules(fns ...*rules.Rule) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = fns
	return r
}
`
var CustomRules = `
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
// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *{{.Name}}Resolvable[T,Val]) Required() *{{.Name}}Resolvable[T,Val] {
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}
`

var Prohibited = `
func (r *{{.Name}}Resolvable[T,Val]) Prohibited() *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}
`

var Prohibits = `
func (r *{{.Name}}Resolvable[T,Val]) Prohibits(other string) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}
`
var Same = `
func (ir *{{.Name}}Resolvable[T,Val]) Same(other string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}
`

var In = `
// TODO - update with typing conversions!
func (ir *{{.Name}}Resolvable[T,Val]) In(allowed ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}
`

var NotIn = `
// TODO - update with typing conversions!
func (ir *{{.Name}}Resolvable[T,Val]) NotIn(disallowed ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}
`

// InFn is the dynamic variant of In: the allowed set AND whether the rule runs
// are resolved per request from the callback, which receives the live field
// context (model, request, sibling field values). Return run=false to skip.
var InFn = `
func (ir *{{.Name}}Resolvable[T,Val]) InFn(fn func(ctx *ctxForm.Field[T]) (allowed []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

// NotInFn is the dynamic variant of NotIn: the disallowed set and whether the
// rule runs are resolved per request. Return run=false to skip.
var NotInFn = `
func (ir *{{.Name}}Resolvable[T,Val]) NotInFn(fn func(ctx *ctxForm.Field[T]) (disallowed []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

// RequiredFn dynamically determines whether the field is required. The callback
// drives both the validation rule AND the field's RequiredBool resolvable, so
// the asterisk is correct at render time and the value is enforced on submit.
var RequiredFn = `
func (r *{{.Name}}Resolvable[T,Val]) RequiredFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Required()))
	return r
}
`

// RulesFn computes the entire rule set for the field at validation time from a
// callback - the dynamic counterpart of Rules(...). The returned rules are run
// and aggregated; a Required rule surfaced here still marks the field required.
var RulesFn = `
func (r *{{.Name}}Resolvable[T,Val]) RulesFn(fn func(ctx *ctxForm.Field[T]) []*rules.Rule) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule](fn)))
	return r
}
`

var NoImplicitRules = `
func (ir *{{.Name}}Resolvable[T,Val]) NoImplicitRules() *{{.Name}}Resolvable[T,Val] {
	ir.ImplicitRulesBool = false
	return ir
}
`

var MaxLength = `
// MaxLength validates that the field value does not exceed the given length.
func (ir *{{.Name}}Resolvable[T,Val]) MaxLength(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}
`

var MinLength = `
// MinLength validates that the field value is at least the given length.
func (ir *{{.Name}}Resolvable[T,Val]) MinLength(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}
`

var ExactLength = `
// ExactLength validates that the field value is exactly the given length.
func (ir *{{.Name}}Resolvable[T,Val]) ExactLength(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}
`

var LengthBetween = `
// LengthBetween validates that the field value length is between min and max (inclusive).
func (ir *{{.Name}}Resolvable[T,Val]) LengthBetween(min, max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}
`
