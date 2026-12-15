package rules

var NumberRules = map[string]string{
	"Decimals":           Decimals,
	"Digits":             Digits,
	"Equals":             Equals,
	"EqualsInteger":      EqualsInteger,
	"GreaterThan":        GreaterThan,
	"GreaterThanOrEqual": GreaterThanOrEqual,
	"Integer":            Integer,
	"LessThan":           LessThan,
	"LessThanOrEqual":    LessThanOrEqual,
	"NumberBetween":      NumberBetween,
	"Numeric":            Numeric,
	"Step":               Step,
}

var Numeric = `
// Numeric fails if any non-empty value cannot be parsed as an integer or decimal number.
func (ir *{{.Name}}Resolvable[T]) Numeric() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}

// NumericFn runs Numeric only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) NumericFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("NumericFn", fn), rules.Numeric()))
	return ir
}
`

var Integer = `
// Integer fails if any non-empty value cannot be parsed as a whole number.
func (ir *{{.Name}}Resolvable[T]) Integer() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}

// IntegerFn runs Integer only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) IntegerFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IntegerFn", fn), rules.Integer()))
	return ir
}
`

var Decimals = `
// Decimals fails if any non-empty value has more than maxPlaces decimal digits.
func (ir *{{.Name}}Resolvable[T]) Decimals(maxPlaces int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}

// DecimalsFn is the dynamic variant of Decimals; resolves the max decimal places per request.
func (ir *{{.Name}}Resolvable[T]) DecimalsFn(fn func(ctx *ctxform.Field[T]) (maxPlaces int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DecimalsFn(field.AdaptRuleArgs2[T, int]("DecimalsFn", fn)))
	return ir
}
`

var NumberBetween = `
// NumberBetween fails if any non-empty numeric value is outside [min, max].
func (ir *{{.Name}}Resolvable[T]) NumberBetween(min, max float64) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}

// NumberBetweenFn is the dynamic variant of NumberBetween; resolves min and max per request.
func (ir *{{.Name}}Resolvable[T]) NumberBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max float64, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetweenFn(field.AdaptRuleArgs3[T, float64, float64]("NumberBetweenFn", fn)))
	return ir
}
`

var Digits = `
// Digits fails if any non-empty value is not exactly n numeric digits long.
func (ir *{{.Name}}Resolvable[T]) Digits(length int) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}

// DigitsFn is the dynamic variant of Digits; resolves the required digit count per request.
func (ir *{{.Name}}Resolvable[T]) DigitsFn(fn func(ctx *ctxform.Field[T]) (n int, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DigitsFn(field.AdaptRuleArgs2[T, int]("DigitsFn", fn)))
	return ir
}
`

var EqualsInteger = `
// EqualsInteger fails if any non-empty value does not equal target as an integer.
func (ir *{{.Name}}Resolvable[T]) EqualsInteger(target int64) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}

// EqualsIntegerFn is the dynamic variant of EqualsInteger; resolves the target per request.
func (ir *{{.Name}}Resolvable[T]) EqualsIntegerFn(fn func(ctx *ctxform.Field[T]) (target int64, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsIntegerFn(field.AdaptRuleArgs2[T, int64]("EqualsIntegerFn", fn)))
	return ir
}
`

var Equals = `
// Equals fails if any non-empty float value differs from target by more than epsilon (default 1e-9).
func (ir *{{.Name}}Resolvable[T]) Equals(target float64, epsilon ...float64) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}

// EqualsFn is the dynamic variant of Equals (uses default epsilon); resolves the target per request.
func (ir *{{.Name}}Resolvable[T]) EqualsFn(fn func(ctx *ctxform.Field[T]) (target float64, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsFn(field.AdaptRuleArgs2[T, float64]("EqualsFn", fn)))
	return ir
}
`

var GreaterThan = `
// GreaterThan fails if any non-empty float value is not strictly greater than threshold.
func (ir *{{.Name}}Resolvable[T]) GreaterThan(target float64) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}

// GreaterThanFn is the dynamic variant of GreaterThan; resolves the threshold per request.
func (ir *{{.Name}}Resolvable[T]) GreaterThanFn(fn func(ctx *ctxform.Field[T]) (threshold float64, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanFn(field.AdaptRuleArgs2[T, float64]("GreaterThanFn", fn)))
	return ir
}
`

var GreaterThanOrEqual = `
// GreaterThanOrEqual fails if any non-empty float value is less than threshold (with epsilon tolerance).
func (ir *{{.Name}}Resolvable[T]) GreaterThanOrEqual(target float64, epsilon ...float64) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}

// GreaterThanOrEqualFn is the dynamic variant of GreaterThanOrEqual (uses default epsilon); resolves the threshold per request.
func (ir *{{.Name}}Resolvable[T]) GreaterThanOrEqualFn(fn func(ctx *ctxform.Field[T]) (threshold float64, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqualFn(field.AdaptRuleArgs2[T, float64]("GreaterThanOrEqualFn", fn)))
	return ir
}
`

var LessThan = `
// LessThan fails if any non-empty float value is not strictly less than threshold.
func (ir *{{.Name}}Resolvable[T]) LessThan(target float64) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}

// LessThanFn is the dynamic variant of LessThan; resolves the threshold per request.
func (ir *{{.Name}}Resolvable[T]) LessThanFn(fn func(ctx *ctxform.Field[T]) (threshold float64, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanFn(field.AdaptRuleArgs2[T, float64]("LessThanFn", fn)))
	return ir
}
`

var LessThanOrEqual = `
// LessThanOrEqual fails if any non-empty float value exceeds threshold (with epsilon tolerance).
func (ir *{{.Name}}Resolvable[T]) LessThanOrEqual(target float64, epsilon ...float64) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

// LessThanOrEqualFn is the dynamic variant of LessThanOrEqual (uses default epsilon); resolves the threshold per request.
func (ir *{{.Name}}Resolvable[T]) LessThanOrEqualFn(fn func(ctx *ctxform.Field[T]) (threshold float64, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqualFn(field.AdaptRuleArgs2[T, float64]("LessThanOrEqualFn", fn)))
	return ir
}
`

var Step = `
// Step fails if any non-empty value is not a multiple of step.
func (ir *{{.Name}}Resolvable[T]) Step(step float64, epsilon ...float64) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Step(step, epsilon...))
	return ir
}

// StepFn is the dynamic variant of Step; resolves the step size per request.
func (ir *{{.Name}}Resolvable[T]) StepFn(fn func(ctx *ctxform.Field[T]) (step float64, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StepFn(field.AdaptRuleArgs2[T, float64]("StepFn", fn)))
	return ir
}
`
