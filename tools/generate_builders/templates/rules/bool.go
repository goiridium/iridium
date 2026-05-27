package rules

var BoolRules = map[string]string{
	"Accepted":   Accepted,
	"AcceptedIf": AcceptedIf,
	"Boolean":    Boolean,
	"Declined":   Declined,
	"DeclinedIf": DeclinedIf,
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

var AcceptedIf = `
// AcceptedIf runs Accepted only when the named field's value equals the expected set.
func (ir *{{.Name}}Resolvable[T,Val]) AcceptedIf(fieldName string, equals []string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(fieldName, equals))
	return ir
}

// AcceptedIfFn is the dynamic variant of AcceptedIf; resolves field name, expected values, and run flag per request.
func (ir *{{.Name}}Resolvable[T,Val]) AcceptedIfFn(fn func(ctx *ctxForm.Field[T]) (fieldName string, equals []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIfFn(field.AdaptRuleArgs3[T, string, []string, bool](fn)))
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

const DeclinedIf = `
// DeclinedIf runs Declined only when the named field equals the expected value.
func (ir *{{.Name}}Resolvable[T,Val]) DeclinedIf(fieldName string, equals string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(fieldName, equals))
	return ir
}

// DeclinedIfFn is the dynamic variant of DeclinedIf; resolves field name, expected value, and run flag per request.
func (ir *{{.Name}}Resolvable[T,Val]) DeclinedIfFn(fn func(ctx *ctxForm.Field[T]) (fieldName string, equals string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIfFn(field.AdaptRuleArgs3[T, string, string, bool](fn)))
	return ir
}
`
