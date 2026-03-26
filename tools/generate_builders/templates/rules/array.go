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
`

var ArrayDoesntContain = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayDoesntContain(needle string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}
`

var ArrayDistinct = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayDistinct() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}
`

var ArrayCount = `
// ArrayCount validates that the array has exactly the given number of elements.
func (ir *{{.Name}}Resolvable[T,Val]) ArrayCount(count int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}
`

var ArrayMinCount = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayMinCount(min int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}
`

var ArrayMaxCount = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayMaxCount(max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}
`

var ArrayCountBetween = `
func (ir *{{.Name}}Resolvable[T,Val]) ArrayCountBetween(min, max int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}
`
