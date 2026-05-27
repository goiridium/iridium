package rules

var ArrayRules = map[string]string{
	"ArrayContains":      ArrayContains,
	"ArrayCount":         ArrayCount,
	"ArrayCountBetween":  ArrayCountBetween,
	"ArrayDistinct":      ArrayDistinct,
	"ArrayDoesntContain": ArrayDoesntContain,
	"ArrayMaxCount":      ArrayMaxCount,
	"ArrayMinCount":      ArrayMinCount,
}

var ArrayContains = `
// ArrayContains fails if the value slice does not contain needle at least once.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayContains(needle string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayContainsFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}
`

var ArrayDoesntContain = `
// ArrayDoesntContain fails if the value slice contains needle anywhere.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayDoesntContain(needle string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayDoesntContainFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}
`

var ArrayDistinct = `
// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayDistinct() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayDistinctFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.ArrayDistinct()))
	return ir
}
`

var ArrayCount = `
// ArrayCount fails if the number of items in the slice is not exactly count.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayCount(count int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayCountFn(fn func(ctx *ctxForm.Field[T]) (count int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var ArrayMinCount = `
// ArrayMinCount fails if fewer than min non-empty items are present.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayMinCount(min int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayMinCountFn(fn func(ctx *ctxForm.Field[T]) (min int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var ArrayMaxCount = `
// ArrayMaxCount fails if more than max non-empty items are present.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayMaxCount(max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayMaxCountFn(fn func(ctx *ctxForm.Field[T]) (max int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var ArrayCountBetween = `
// ArrayCountBetween fails if the number of non-empty items is outside [min, max].
func (ir *{{.Name}}Resolvable[T,Val]) ArrayCountBetween(min, max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min and max per request.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayCountBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}
`
