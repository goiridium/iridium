package rules

var DateRules = map[string]string{
	"DateAfter":         DateAfter,
	"DateAfterOrEqual":  DateAfterOrEqual,
	"DateBefore":        DateBefore,
	"DateBeforeOrEqual": DateBeforeOrEqual,
	"DateEquals":        DateEquals,
	"HourIncrement":     HourIncrement,
	"MinuteIncrement":   MinuteIncrement,
}

var DateAfter = `
func (ir *{{.Name}}Resolvable[T,Val]) DateAfter(min time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfter(min))
	return ir
}
`

var DateAfterOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) DateAfterOrEqual(min time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterOrEqual(min))
	return ir
}
`

var DateBefore = `
func (ir *{{.Name}}Resolvable[T,Val]) DateBefore(max time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBefore(max))
	return ir
}
`

var DateBeforeOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) DateBeforeOrEqual(max time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeOrEqual(max))
	return ir
}
`
var DateEquals = `
func (ir *{{.Name}}Resolvable[T,Val]) DateEquals(exact time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeEquals(exact))
	return ir
}
`

var HourIncrement = `
// HourIncrement validates that the hour component is a multiple of the given increment.
func (ir *{{.Name}}Resolvable[T,Val]) HourIncrement(increment uint) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.HourIncrement(increment))
	return ir
}
`

var MinuteIncrement = `
// MinuteIncrement validates that the minute component is a multiple of the given increment.
func (ir *{{.Name}}Resolvable[T,Val]) MinuteIncrement(increment uint) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinuteIncrement(increment))
	return ir
}
`
