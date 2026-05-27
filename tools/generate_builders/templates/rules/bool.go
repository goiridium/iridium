package rules

var BoolRules = map[string]string{
	"Accepted": Accepted,
	"Boolean":  Boolean,
	"Declined": Declined,
}

var Accepted = `
// Accepted fails if any non-empty value is not a truthy boolean (true, 1, on, yes). Marks the field as required.
func (ir *{{.Name}}Resolvable[T,Val]) Accepted() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}

// AcceptedFn runs Accepted only when the callback returns true.
func (ir *{{.Name}}Resolvable[T,Val]) AcceptedFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Accepted()))
	return ir
}
`

var Boolean = `
// Boolean fails if any non-empty value is not a recognised boolean string (true/false, 1/0, on/off, yes/no).
func (ir *{{.Name}}Resolvable[T,Val]) Boolean() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}

// BooleanFn runs Boolean only when the callback returns true.
func (ir *{{.Name}}Resolvable[T,Val]) BooleanFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Boolean()))
	return ir
}
`

var Declined = `
// Declined fails if any non-empty value is not a falsy boolean (false, 0, off, no). Marks the field as required.
func (ir *{{.Name}}Resolvable[T,Val]) Declined() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}

// DeclinedFn runs Declined only when the callback returns true.
func (ir *{{.Name}}Resolvable[T,Val]) DeclinedFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Declined()))
	return ir
}
`
