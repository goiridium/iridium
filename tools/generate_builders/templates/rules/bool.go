package rules

var BoolRules = map[string]string{
	"Accepted":   Accepted,
	"AcceptedIf": AcceptedIf,
	"Boolean":    Boolean,
	"Declined":   Declined,
	"DeclinedIf": DeclinedIf,
}

var Accepted = `
func (ir *{{.Name}}Resolvable[T,Val]) Accepted() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}
`

var AcceptedIf = `
func (ir *{{.Name}}Resolvable[T,Val]) AcceptedIf(field string, equals []string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(field, equals))
	return ir
}
`

var Boolean = `
func (ir *{{.Name}}Resolvable[T,Val]) Boolean() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}
`

var Declined = `
func (ir *{{.Name}}Resolvable[T,Val]) Declined() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}
`

const DeclinedIf = `
func (ir *{{.Name}}Resolvable[T,Val]) DeclinedIf(field string, equals string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(field, equals))
	return ir
}
`
