package rules

var GeneralRules = map[string]string{
	"Rules":          Rules,
	"RulesFn":        RulesFn,
	"CustomRules":    CustomRules,
	"CustomArrRules": CustomArrRules,
	"Required":       Required,
	"RequiredFn":     RequiredFn,
	"Prohibited":     Prohibited,
	"Prohibits":      Prohibits,
	"Same":           Same,
	"In":             In,
	"NotIn":          NotIn,
	"NoImplicitRules": NoImplicitRules,
	"MaxLength":      MaxLength,
	"MinLength":      MinLength,
	"ExactLength":    ExactLength,
	"LengthBetween":  LengthBetween,
	"Single":         Single,
	"Is":             Is,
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

func (r *{{.Name}}Resolvable[T,Val]) ProhibitedFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Prohibited()))
	return r
}
`

var Prohibits = `
func (r *{{.Name}}Resolvable[T,Val]) Prohibits(other string) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (r *{{.Name}}Resolvable[T,Val]) ProhibitsFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return r
}
`

var Same = `
func (ir *{{.Name}}Resolvable[T,Val]) Same(other string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) SameFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}
`

var In = `
// TODO - update with typing conversions!
func (ir *{{.Name}}Resolvable[T,Val]) In(allowed ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) InFn(fn func(ctx *ctxForm.Field[T]) (allowed []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

var NotIn = `
// TODO - update with typing conversions!
func (ir *{{.Name}}Resolvable[T,Val]) NotIn(disallowed ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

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

func (ir *{{.Name}}Resolvable[T,Val]) MaxLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var MinLength = `
// MinLength validates that the field value is at least the given length.
func (ir *{{.Name}}Resolvable[T,Val]) MinLength(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) MinLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var ExactLength = `
// ExactLength validates that the field value is exactly the given length.
func (ir *{{.Name}}Resolvable[T,Val]) ExactLength(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) ExactLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var LengthBetween = `
// LengthBetween validates that the field value length is between min and max (inclusive).
func (ir *{{.Name}}Resolvable[T,Val]) LengthBetween(min, max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) LengthBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}
`

var Single = `
func (ir *{{.Name}}Resolvable[T,Val]) Single() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) SingleFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Single()))
	return ir
}
`

var Is = `
func (ir *{{.Name}}Resolvable[T,Val]) Is(expected []string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) IsFn(fn func(ctx *ctxForm.Field[T]) (expected []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`
