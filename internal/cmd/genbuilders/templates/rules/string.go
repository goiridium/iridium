package rules

var StringRules = map[string]string{
	"Alpha":             Alpha,
	"AlphaNumeric":      AlphaNumeric,
	"AlphaDash":         AlphaDash,
	"Ascii":             Ascii,
	"DoesntEndWith":     DoesntEndWith,
	"DoesntStartWith":   DoesntStartWith,
	"Email":             Email,
	"EndsWith":          EndsWith,
	"IPAddress":         IPAddress,
	"IPAddressWithPort": IPAddressWithPort,
	"JSON":              JSON,
	"Lowercase":         Lowercase,
	"NotRegex":          NotRegex,
	"Regex":             Regex,
	"StartsWith":        StartsWith,
	"Uppercase":         Uppercase,
}

var Alpha = `
// Alpha fails if any non-empty value contains a character that is not a letter (a-z, A-Z).
func (ir *{{.Name}}Resolvable[T]) Alpha() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}

// AlphaFn runs Alpha only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) AlphaFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaFn", fn), rules.Alpha()))
	return ir
}
`

var AlphaNumeric = `
// AlphaNumeric fails if any non-empty value contains a character that is not a letter or digit.
func (ir *{{.Name}}Resolvable[T]) AlphaNumeric() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}

// AlphaNumericFn runs AlphaNumeric only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) AlphaNumericFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaNumericFn", fn), rules.AlphaNumeric()))
	return ir
}
`

var AlphaDash = `
// AlphaDash fails if any non-empty value contains a character other than letters, digits, hyphens, or underscores.
func (ir *{{.Name}}Resolvable[T]) AlphaDash() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) AlphaDashFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaDashFn", fn), rules.AlphaDash()))
	return ir
}
`

var Ascii = `
// Ascii fails if any byte in any value exceeds the ASCII range (> 127).
func (ir *{{.Name}}Resolvable[T]) Ascii() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}

// AsciiFn runs Ascii only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) AsciiFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AsciiFn", fn), rules.Ascii()))
	return ir
}
`

var Regex = `
// Regex fails if any non-empty value does not match the supplied regular expression.
// Use anchors when the entire value must match, such as ^[A-Za-z-]+$.
func (ir *{{.Name}}Resolvable[T]) Regex(pattern string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Regex(pattern))
	return ir
}

// RegexFn is the dynamic variant of Regex; resolves the pattern per request.
func (ir *{{.Name}}Resolvable[T]) RegexFn(fn func(ctx *ctxform.Field[T]) (pattern string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.RegexFn(field.AdaptRuleArgs2[T, string]("RegexFn", fn)))
	return ir
}
`

var NotRegex = `
// NotRegex fails if any non-empty value matches the supplied regular expression: the reverse of Regex.
func (ir *{{.Name}}Resolvable[T]) NotRegex(pattern string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotRegex(pattern))
	return ir
}

// NotRegexFn is the dynamic variant of NotRegex; resolves the pattern per request.
func (ir *{{.Name}}Resolvable[T]) NotRegexFn(fn func(ctx *ctxform.Field[T]) (pattern string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotRegexFn(field.AdaptRuleArgs2[T, string]("NotRegexFn", fn)))
	return ir
}
`

var Lowercase = `
// Lowercase fails if any value is not entirely lowercase.
func (ir *{{.Name}}Resolvable[T]) Lowercase() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}

// LowercaseFn runs Lowercase only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) LowercaseFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("LowercaseFn", fn), rules.Lowercase()))
	return ir
}
`

var Uppercase = `
// Uppercase fails if any value is not entirely uppercase.
func (ir *{{.Name}}Resolvable[T]) Uppercase() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}

// UppercaseFn runs Uppercase only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) UppercaseFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("UppercaseFn", fn), rules.Uppercase()))
	return ir
}
`

var StartsWith = `
// StartsWith fails if any non-empty value does not begin with at least one of the given prefixes.
func (ir *{{.Name}}Resolvable[T]) StartsWith(prefixes ...string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}

// StartsWithFn is the dynamic variant of StartsWith; resolves the prefix set per request.
func (ir *{{.Name}}Resolvable[T]) StartsWithFn(fn func(ctx *ctxform.Field[T]) (prefixes []string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWithFn(field.AdaptRuleArgs2[T, []string]("StartsWithFn", fn)))
	return ir
}
`

var DoesntStartWith = `
// DoesntStartWith fails if any non-empty value begins with one of the given prefixes.
func (ir *{{.Name}}Resolvable[T]) DoesntStartWith(prefixes ...string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWith(prefixes...))
	return ir
}

// DoesntStartWithFn is the dynamic variant of DoesntStartWith; resolves the prefix set per request.
func (ir *{{.Name}}Resolvable[T]) DoesntStartWithFn(fn func(ctx *ctxform.Field[T]) (prefixes []string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWithFn(field.AdaptRuleArgs2[T, []string]("DoesntStartWithFn", fn)))
	return ir
}
`

var EndsWith = `
// EndsWith fails if any non-empty value does not end with at least one of the given suffixes.
func (ir *{{.Name}}Resolvable[T]) EndsWith(suffixes ...string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}

// EndsWithFn is the dynamic variant of EndsWith; resolves the suffix set per request.
func (ir *{{.Name}}Resolvable[T]) EndsWithFn(fn func(ctx *ctxform.Field[T]) (suffixes []string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWithFn(field.AdaptRuleArgs2[T, []string]("EndsWithFn", fn)))
	return ir
}
`

var DoesntEndWith = `
// DoesntEndWith fails if any non-empty value ends with one of the given suffixes.
func (ir *{{.Name}}Resolvable[T]) DoesntEndWith(suffixes ...string) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}

// DoesntEndWithFn is the dynamic variant of DoesntEndWith; resolves the suffix set per request.
func (ir *{{.Name}}Resolvable[T]) DoesntEndWithFn(fn func(ctx *ctxform.Field[T]) (suffixes []string, run bool, err error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWithFn(field.AdaptRuleArgs2[T, []string]("DoesntEndWithFn", fn)))
	return ir
}
`

var Email = `
// Email fails if any non-empty value is not a valid RFC 5322 email address.
func (ir *{{.Name}}Resolvable[T]) Email() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}

// EmailFn runs Email only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) EmailFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("EmailFn", fn), rules.Email()))
	return ir
}
`

var IPAddress = `
// IPAddress fails if any non-empty value is not a valid IPv4 or IPv6 address.
func (ir *{{.Name}}Resolvable[T]) IPAddress() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}

// IPAddressFn runs IPAddress only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) IPAddressFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IPAddressFn", fn), rules.IPAddress()))
	return ir
}
`

var IPAddressWithPort = `
// IPAddressWithPort fails if any non-empty value is not a valid IP address with a port.
func (ir *{{.Name}}Resolvable[T]) IPAddressWithPort() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddressWithPort())
	return ir
}

// IPAddressWithPortFn runs IPAddressWithPort only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) IPAddressWithPortFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IPAddressWithPortFn", fn), rules.IPAddressWithPort()))
	return ir
}
`

var JSON = `
// JSON fails if any non-empty value is not valid JSON.
func (ir *{{.Name}}Resolvable[T]) JSON() *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.JSON())
	return ir
}

// JSONFn runs JSON only when the callback returns true.
func (ir *{{.Name}}Resolvable[T]) JSONFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *{{.Name}}Resolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("JSONFn", fn), rules.JSON()))
	return ir
}
`
