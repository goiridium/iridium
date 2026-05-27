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

func (ir *{{.Name}}Resolvable[T,Val]) AcceptedFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Accepted()))
	return ir
}
`

var AcceptedIf = `
func (ir *{{.Name}}Resolvable[T,Val]) AcceptedIf(fieldName string, equals []string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(fieldName, equals))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) AcceptedIfFn(fn func(ctx *ctxForm.Field[T]) (fieldName string, equals []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIfFn(field.AdaptRuleArgs3[T, string, []string, bool](fn)))
	return ir
}
`

var Boolean = `
func (ir *{{.Name}}Resolvable[T,Val]) Boolean() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) BooleanFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Boolean()))
	return ir
}
`

var Declined = `
func (ir *{{.Name}}Resolvable[T,Val]) Declined() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DeclinedFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Declined()))
	return ir
}
`

const DeclinedIf = `
func (ir *{{.Name}}Resolvable[T,Val]) DeclinedIf(fieldName string, equals string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(fieldName, equals))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DeclinedIfFn(fn func(ctx *ctxForm.Field[T]) (fieldName string, equals string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIfFn(field.AdaptRuleArgs3[T, string, string, bool](fn)))
	return ir
}
`
