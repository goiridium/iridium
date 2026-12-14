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
// DateAfter fails if any non-empty datetime value is not strictly after min.
func (ir *{{.Name}}Resolvable[T]) DateAfter(min time.Time) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfter(min))
	return ir
}

// DateAfterFn is the dynamic variant of DateAfter; resolves the minimum time per request.
func (ir *{{.Name}}Resolvable[T]) DateAfterFn(fn func(ctx *ctxform.Field[T]) (min time.Time, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterFn(field.AdaptRuleArgs2[T, time.Time]("DateAfterFn", fn)))
	return ir
}
`

var DateAfterOrEqual = `
// DateAfterOrEqual fails if any non-empty datetime value is before min.
func (ir *{{.Name}}Resolvable[T]) DateAfterOrEqual(min time.Time) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterOrEqual(min))
	return ir
}

// DateAfterOrEqualFn is the dynamic variant of DateAfterOrEqual; resolves the minimum time per request.
func (ir *{{.Name}}Resolvable[T]) DateAfterOrEqualFn(fn func(ctx *ctxform.Field[T]) (min time.Time, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterOrEqualFn(field.AdaptRuleArgs2[T, time.Time]("DateAfterOrEqualFn", fn)))
	return ir
}
`

var DateBefore = `
// DateBefore fails if any non-empty datetime value is not strictly before max.
func (ir *{{.Name}}Resolvable[T]) DateBefore(max time.Time) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBefore(max))
	return ir
}

// DateBeforeFn is the dynamic variant of DateBefore; resolves the maximum time per request.
func (ir *{{.Name}}Resolvable[T]) DateBeforeFn(fn func(ctx *ctxform.Field[T]) (max time.Time, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeFn(field.AdaptRuleArgs2[T, time.Time]("DateBeforeFn", fn)))
	return ir
}
`

var DateBeforeOrEqual = `
// DateBeforeOrEqual fails if any non-empty datetime value is after max.
func (ir *{{.Name}}Resolvable[T]) DateBeforeOrEqual(max time.Time) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeOrEqual(max))
	return ir
}

// DateBeforeOrEqualFn is the dynamic variant of DateBeforeOrEqual; resolves the maximum time per request.
func (ir *{{.Name}}Resolvable[T]) DateBeforeOrEqualFn(fn func(ctx *ctxform.Field[T]) (max time.Time, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeOrEqualFn(field.AdaptRuleArgs2[T, time.Time]("DateBeforeOrEqualFn", fn)))
	return ir
}
`

var DateEquals = `
// DateEquals fails if any non-empty datetime value does not equal the exact time.
func (ir *{{.Name}}Resolvable[T]) DateEquals(exact time.Time) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeEquals(exact))
	return ir
}

// DateEqualsFn is the dynamic variant of DateEquals; resolves the exact time per request.
func (ir *{{.Name}}Resolvable[T]) DateEqualsFn(fn func(ctx *ctxform.Field[T]) (exact time.Time, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeEqualsFn(field.AdaptRuleArgs2[T, time.Time]("DateEqualsFn", fn)))
	return ir
}
`

var HourIncrement = `
// HourIncrement fails if the hour component of the datetime is not a multiple of increment.
func (ir *{{.Name}}Resolvable[T]) HourIncrement(increment uint) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.HourIncrement(increment))
	return ir
}

// HourIncrementFn is the dynamic variant of HourIncrement; resolves the increment per request.
func (ir *{{.Name}}Resolvable[T]) HourIncrementFn(fn func(ctx *ctxform.Field[T]) (increment uint, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.HourIncrementFn(field.AdaptRuleArgs2[T, uint]("HourIncrementFn", fn)))
	return ir
}
`

var MinuteIncrement = `
// MinuteIncrement fails if the minute component of the datetime is not a multiple of increment.
func (ir *{{.Name}}Resolvable[T]) MinuteIncrement(increment uint) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinuteIncrement(increment))
	return ir
}

// MinuteIncrementFn is the dynamic variant of MinuteIncrement; resolves the increment per request.
func (ir *{{.Name}}Resolvable[T]) MinuteIncrementFn(fn func(ctx *ctxform.Field[T]) (increment uint, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinuteIncrementFn(field.AdaptRuleArgs2[T, uint]("MinuteIncrementFn", fn)))
	return ir
}
`
