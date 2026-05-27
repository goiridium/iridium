package rules

var DateRules = map[string]string{
	"DateAfter":         DateAfter,
	"DateAfterOrEqual":  DateAfterOrEqual,
	"DateBefore":        DateBefore,
	"DateBeforeOrEqual": DateBeforeOrEqual,
	"DateEquals":        DateEquals,
	"HourIncrement":     HourIncrement,
	"MinuteIncrement":   MinuteIncrement,
}

var DateAfter = `
func (ir *{{.Name}}Resolvable[T,Val]) DateAfter(min time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfter(min))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DateAfterFn(fn func(ctx *ctxForm.Field[T]) (min time.Time, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterFn(field.AdaptRuleArgs2[T, time.Time, bool](fn)))
	return ir
}
`

var DateAfterOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) DateAfterOrEqual(min time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterOrEqual(min))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DateAfterOrEqualFn(fn func(ctx *ctxForm.Field[T]) (min time.Time, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterOrEqualFn(field.AdaptRuleArgs2[T, time.Time, bool](fn)))
	return ir
}
`

var DateBefore = `
func (ir *{{.Name}}Resolvable[T,Val]) DateBefore(max time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBefore(max))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DateBeforeFn(fn func(ctx *ctxForm.Field[T]) (max time.Time, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeFn(field.AdaptRuleArgs2[T, time.Time, bool](fn)))
	return ir
}
`

var DateBeforeOrEqual = `
func (ir *{{.Name}}Resolvable[T,Val]) DateBeforeOrEqual(max time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeOrEqual(max))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DateBeforeOrEqualFn(fn func(ctx *ctxForm.Field[T]) (max time.Time, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeOrEqualFn(field.AdaptRuleArgs2[T, time.Time, bool](fn)))
	return ir
}
`

var DateEquals = `
func (ir *{{.Name}}Resolvable[T,Val]) DateEquals(exact time.Time) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeEquals(exact))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DateEqualsFn(fn func(ctx *ctxForm.Field[T]) (exact time.Time, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeEqualsFn(field.AdaptRuleArgs2[T, time.Time, bool](fn)))
	return ir
}
`

var HourIncrement = `
// HourIncrement validates that the hour component is a multiple of the given increment.
func (ir *{{.Name}}Resolvable[T,Val]) HourIncrement(increment uint) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.HourIncrement(increment))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) HourIncrementFn(fn func(ctx *ctxForm.Field[T]) (increment uint, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.HourIncrementFn(field.AdaptRuleArgs2[T, uint, bool](fn)))
	return ir
}
`

var MinuteIncrement = `
// MinuteIncrement validates that the minute component is a multiple of the given increment.
func (ir *{{.Name}}Resolvable[T,Val]) MinuteIncrement(increment uint) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinuteIncrement(increment))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) MinuteIncrementFn(fn func(ctx *ctxForm.Field[T]) (increment uint, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinuteIncrementFn(field.AdaptRuleArgs2[T, uint, bool](fn)))
	return ir
}
`
