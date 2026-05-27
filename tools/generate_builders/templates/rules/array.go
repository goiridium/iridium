package rules

var ArrayRules = map[string]string{
	"ArrayContains":      ArrayContains,
	"ArrayDoesntContain": ArrayDoesntContain,
	"ArrayDistinct":      ArrayDistinct,
	"ArrayCount":         ArrayCount,
	"ArrayMinCount":      ArrayMinCount,
	"ArrayMaxCount":      ArrayMaxCount,
	"ArrayCountBetween":  ArrayCountBetween,
}

var ArrayContains = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayContains(needle string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) ArrayContainsFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}
`

var ArrayDoesntContain = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayDoesntContain(needle string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) ArrayDoesntContainFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}
`

var ArrayDistinct = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayDistinct() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) ArrayDistinctFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.ArrayDistinct()))
	return ir
}
`

var ArrayCount = `
// ArrayCount validates that the array has exactly the given number of elements.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayCount(count int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) ArrayCountFn(fn func(ctx *ctxForm.Field[T]) (count int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var ArrayMinCount = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayMinCount(min int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) ArrayMinCountFn(fn func(ctx *ctxForm.Field[T]) (min int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var ArrayMaxCount = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayMaxCount(max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) ArrayMaxCountFn(fn func(ctx *ctxForm.Field[T]) (max int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var ArrayCountBetween = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayCountBetween(min, max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) ArrayCountBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}
`
