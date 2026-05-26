package rules

var GeneralRules = map[string]string{
	"Rules":           Rules,
	"CustomRules":     CustomRules,
	"CustomArrRules":  CustomArrRules,
	"Required":        Required,
	"RequiredIf":      RequiredIf,
	"RequiredWith":    RequiredWith,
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
var RequiredIf = `
func (r *{{.Name}}Resolvable[T,Val]) RequiredIf(field string, equals []string) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}
`

var RequiredWith = `
func (r *{{.Name}}Resolvable[T,Val]) RequiredWith(fields ...string) *{{.Name}}Resolvable[T,Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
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
