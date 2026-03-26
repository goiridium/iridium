package rules

var NumberRules = map[string]string{
	"Numeric":            Numeric,
	"Decimals":           Decimals,
	"Integer":            Integer,
	"NumberBetween":      NumberBetween,
	"Digits":             Digits,
	"EqualsInteger":      EqualsInteger,
	"Equals":             Equals,
	"GreaterThan":        GreaterThan,
	"GreaterThanOrEqual": GreaterThanOrEqual,
	"LessThan":           LessThan,
	"LessThanOrEqual":    LessThanOrEqual,
	"Step":               Step,
}

var Numeric = `
func (ir *{{.Name}}Resolvable[T,Val]) Numeric() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}
`

var Decimals = `
func (ir *{{.Name}}Resolvable[T,Val]) Decimals(maxPlaces int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}
`

var Integer = `
func (ir *{{.Name}}Resolvable[T,Val]) Integer() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}
`

var NumberBetween = `
func (ir *{{.Name}}Resolvable[T,Val]) NumberBetween(min, max float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}
`

var Digits = `
func (ir *{{.Name}}Resolvable[T,Val]) Digits(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}
`

var EqualsInteger = `
func (ir *{{.Name}}Resolvable[T,Val]) EqualsInteger(target int64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}
`

var Equals = `
func (ir *{{.Name}}Resolvable[T,Val]) Equals(target float64, epsilon ...float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}
`

var GreaterThan = `
func (ir *{{.Name}}Resolvable[T,Val]) GreaterThan(target float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}
`

var GreaterThanOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) GreaterThanOrEqual(target float64, epsilon ...float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}
`

var LessThan = `
func (ir *{{.Name}}Resolvable[T,Val]) LessThan(target float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}
`

var LessThanOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) LessThanOrEqual(target float64, epsilon ...float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}
`

var Step = `
// Step validates that the field value is a multiple of the given step.
func (ir *{{.Name}}Resolvable[T,Val]) Step(step float64, epsilon ...float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Step(step, epsilon...))
	return ir
}
`
