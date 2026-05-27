package rules

var NumberRules = map[string]string{
	"Numeric":            Numeric,
	"Decimals":           Decimals,
	"Integer":            Integer,
	"NumberBetween":      NumberBetween,
	"Digits":             Digits,
	"EqualsInteger":      EqualsInteger,
	"Equals":             Equals,
	"GreaterThan":        GreaterThan,
	"GreaterThanOrEqual": GreaterThanOrEqual,
	"LessThan":           LessThan,
	"LessThanOrEqual":    LessThanOrEqual,
	"Step":               Step,
}

var Numeric = `
func (ir *{{.Name}}Resolvable[T,Val]) Numeric() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) NumericFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Numeric()))
	return ir
}
`

var Decimals = `
func (ir *{{.Name}}Resolvable[T,Val]) Decimals(maxPlaces int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DecimalsFn(fn func(ctx *ctxForm.Field[T]) (maxPlaces int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DecimalsFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var Integer = `
func (ir *{{.Name}}Resolvable[T,Val]) Integer() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) IntegerFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Integer()))
	return ir
}
`

var NumberBetween = `
func (ir *{{.Name}}Resolvable[T,Val]) NumberBetween(min, max float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) NumberBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max float64, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetweenFn(field.AdaptRuleArgs3[T, float64, float64, bool](fn)))
	return ir
}
`

var Digits = `
func (ir *{{.Name}}Resolvable[T,Val]) Digits(length int) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DigitsFn(fn func(ctx *ctxForm.Field[T]) (n int, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DigitsFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}
`

var EqualsInteger = `
func (ir *{{.Name}}Resolvable[T,Val]) EqualsInteger(target int64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) EqualsIntegerFn(fn func(ctx *ctxForm.Field[T]) (target int64, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsIntegerFn(field.AdaptRuleArgs2[T, int64, bool](fn)))
	return ir
}
`

var Equals = `
func (ir *{{.Name}}Resolvable[T,Val]) Equals(target float64, epsilon ...float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) EqualsFn(fn func(ctx *ctxForm.Field[T]) (target float64, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}
`

var GreaterThan = `
func (ir *{{.Name}}Resolvable[T,Val]) GreaterThan(target float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) GreaterThanFn(fn func(ctx *ctxForm.Field[T]) (threshold float64, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}
`

var GreaterThanOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) GreaterThanOrEqual(target float64, epsilon ...float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) GreaterThanOrEqualFn(fn func(ctx *ctxForm.Field[T]) (threshold float64, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqualFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}
`

var LessThan = `
func (ir *{{.Name}}Resolvable[T,Val]) LessThan(target float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) LessThanFn(fn func(ctx *ctxForm.Field[T]) (threshold float64, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}
`

var LessThanOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) LessThanOrEqual(target float64, epsilon ...float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) LessThanOrEqualFn(fn func(ctx *ctxForm.Field[T]) (threshold float64, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqualFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}
`

var Step = `
// Step validates that the field value is a multiple of the given step.
func (ir *{{.Name}}Resolvable[T,Val]) Step(step float64, epsilon ...float64) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Step(step, epsilon...))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) StepFn(fn func(ctx *ctxForm.Field[T]) (step float64, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StepFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}
`
