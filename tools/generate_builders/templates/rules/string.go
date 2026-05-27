package rules

var StringRules = map[string]string{
	"Alpha":           Alpha,
	"AlphaNumeric":    AlphaNumeric,
	"AlphaDash":       AlphaDash,
	"Ascii":           Ascii,
	"DoesntEndWith":   DoesntEndWith,
	"EndsWith":        EndsWith,
	"Lowercase":       Lowercase,
	"Uppercase":       Uppercase,
	"StartsWith":      StartsWith,
	"DoesntStartWith": DoesntStartWith,
	"Email":           Email,
	"IPAddress":       IPAddress,
	"Json":            Json,
}

var Alpha = `
func (ir *{{.Name}}Resolvable[T,Val]) Alpha() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) AlphaFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Alpha()))
	return ir
}
`

var AlphaNumeric = `
func (ir *{{.Name}}Resolvable[T,Val]) AlphaNumeric() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) AlphaNumericFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.AlphaNumeric()))
	return ir
}
`

var AlphaDash = `
func (ir *{{.Name}}Resolvable[T,Val]) AlphaDash() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) AlphaDashFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.AlphaDash()))
	return ir
}
`

var Ascii = `
func (ir *{{.Name}}Resolvable[T,Val]) Ascii() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) AsciiFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Ascii()))
	return ir
}
`

var DoesntEndWith = `
func (ir *{{.Name}}Resolvable[T,Val]) DoesntEndWith(suffixes ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DoesntEndWithFn(fn func(ctx *ctxForm.Field[T]) (suffixes []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

var EndsWith = `
func (ir *{{.Name}}Resolvable[T,Val]) EndsWith(suffixes ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) EndsWithFn(fn func(ctx *ctxForm.Field[T]) (suffixes []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

var Lowercase = `
func (ir *{{.Name}}Resolvable[T,Val]) Lowercase() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) LowercaseFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Lowercase()))
	return ir
}
`

var Uppercase = `
func (ir *{{.Name}}Resolvable[T,Val]) Uppercase() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) UppercaseFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Uppercase()))
	return ir
}
`

var StartsWith = `
func (ir *{{.Name}}Resolvable[T,Val]) StartsWith(prefixes ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) StartsWithFn(fn func(ctx *ctxForm.Field[T]) (prefixes []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

var DoesntStartWith = `
func (ir *{{.Name}}Resolvable[T,Val]) DoesntStartWith(prefixes ...string) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWith(prefixes...))
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) DoesntStartWithFn(fn func(ctx *ctxForm.Field[T]) (prefixes []string, run bool)) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}
`

var Email = `
func (ir *{{.Name}}Resolvable[T,Val]) Email() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}

// EmailFn conditionally applies the Email rule: it runs only when the callback
// returns true at validation time.
func (ir *{{.Name}}Resolvable[T,Val]) EmailFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Email()))
	return ir
}
`

var IPAddress = `
func (ir *{{.Name}}Resolvable[T,Val]) IPAddress() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) IPAddressFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.IPAddress()))
	return ir
}
`

var Json = `
func (ir *{{.Name}}Resolvable[T,Val]) Json() *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *{{.Name}}Resolvable[T,Val]) JsonFn(fn func(ctx *ctxForm.Field[T]) bool) *{{.Name}}Resolvable[T,Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Json()))
	return ir
}
`
