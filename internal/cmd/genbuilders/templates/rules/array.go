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
func (ir *{{.Name}}Resolvable[T]) ArrayContains(needle string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
func (ir *{{.Name}}Resolvable[T]) ArrayContainsFn(fn func(ctx *ctxform.Field[T]) (needle string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string]("ArrayContainsFn", fn)))
	return ir
}
`

var ArrayDoesntContain = `
// ArrayDoesntContain fails if the value slice contains needle anywhere.
func (ir *{{.Name}}Resolvable[T]) ArrayDoesntContain(needle string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
func (ir *{{.Name}}Resolvable[T]) ArrayDoesntContainFn(fn func(ctx *ctxform.Field[T]) (needle string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string]("ArrayDoesntContainFn", fn)))
	return ir
}
`

var ArrayDistinct = `
// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
func (ir *{{.Name}}Resolvable[T]) ArrayDistinct() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) ArrayDistinctFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ArrayDistinctFn", fn), rules.ArrayDistinct()))
	return ir
}
`

var ArrayCount = `
// ArrayCount fails if the number of items in the slice is not exactly count.
func (ir *{{.Name}}Resolvable[T]) ArrayCount(count int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
func (ir *{{.Name}}Resolvable[T]) ArrayCountFn(fn func(ctx *ctxform.Field[T]) (count int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int]("ArrayCountFn", fn)))
	return ir
}
`

var ArrayMinCount = `
// ArrayMinCount fails if fewer than min non-empty items are present.
func (ir *{{.Name}}Resolvable[T]) ArrayMinCount(min int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
func (ir *{{.Name}}Resolvable[T]) ArrayMinCountFn(fn func(ctx *ctxform.Field[T]) (min int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int]("ArrayMinCountFn", fn)))
	return ir
}
`

var ArrayMaxCount = `
// ArrayMaxCount fails if more than max non-empty items are present.
func (ir *{{.Name}}Resolvable[T]) ArrayMaxCount(max int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
func (ir *{{.Name}}Resolvable[T]) ArrayMaxCountFn(fn func(ctx *ctxform.Field[T]) (max int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int]("ArrayMaxCountFn", fn)))
	return ir
}
`

var ArrayCountBetween = `
// ArrayCountBetween fails if the number of non-empty items is outside [min, max].
func (ir *{{.Name}}Resolvable[T]) ArrayCountBetween(min, max int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min and max per request.
func (ir *{{.Name}}Resolvable[T]) ArrayCountBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int]("ArrayCountBetweenFn", fn)))
	return ir
}
`
