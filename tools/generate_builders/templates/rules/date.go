package rules

var DateRules = map[string]string{
	"DateAfter":         DateAfter,
	"DateAfterOrEqual":  DateAfterOrEqual,
	"DateBefore":        DateBefore,
	"DateBeforeOrEqual": DateBeforeOrEqual,
	"DateEquals":        DateEquals,
}

var DateAfter = `
func (ir *{{.Name}}Resolvable[T,Val]) DateAfter(min time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}
`

var DateAfterOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) DateAfterOrEqual(min time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}
`

var DateBefore = `
func (ir *{{.Name}}Resolvable[T,Val]) DateBefore(max time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}
`

var DateBeforeOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) DateBeforeOrEqual(max time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}
`
var DateEquals = `
func (ir *{{.Name}}Resolvable[T,Val]) DateEquals(exact time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}
`
