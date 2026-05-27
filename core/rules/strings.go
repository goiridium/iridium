package rules

import (
	"encoding/json"
	"net"
	"net/mail"
	"strings"
	"unicode"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/i18n"
)

// Alpha fails if any non-empty value contains a character that is not a letter (a-z, A-Z).
func Alpha() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if strings.IndexFunc(s, func(c rune) bool {
					return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'))
				}) != -1 {
					return false, w(i18n.T("validation.alpha"))
				}
			}
			return true, []string{}
		},
	}
}

// AlphaFn runs Alpha only when the callback returns true.
func AlphaFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Alpha()) }

// AlphaNumeric fails if any non-empty value contains a character that is not a letter or digit.
func AlphaNumeric() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if strings.IndexFunc(s, func(c rune) bool {
					return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'))
				}) != -1 {
					return false, w(i18n.T("validation.alpha_numeric"))
				}
			}
			return true, []string{}
		},
	}
}

// AlphaNumericFn runs AlphaNumeric only when the callback returns true.
func AlphaNumericFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule {
	return Conditional(fn, AlphaNumeric())
}

// AlphaDash fails if any non-empty value contains a character other than letters, digits, hyphens, or underscores.
func AlphaDash() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if strings.IndexFunc(s, func(c rune) bool {
					return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_')
				}) != -1 {
					return false, w(i18n.T("validation.alpha_dash"))
				}
			}
			return true, []string{}
		},
	}
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func AlphaDashFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, AlphaDash()) }

// Ascii fails if any byte in any value exceeds the ASCII range (> 127).
func Ascii() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				for i := 0; i < len(s); i++ {
					if s[i] > unicode.MaxASCII {
						return false, w(i18n.T("validation.ascii"))
					}
				}
			}
			return true, []string{}
		},
	}
}

// AsciiFn runs Ascii only when the callback returns true.
func AsciiFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Ascii()) }

// Lowercase fails if any value is not entirely lowercase.
func Lowercase() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s != strings.ToLower(s) {
					return false, w(i18n.T("validation.lowercase"))
				}
			}
			return true, []string{}
		},
	}
}

// LowercaseFn runs Lowercase only when the callback returns true.
func LowercaseFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Lowercase()) }

// Uppercase fails if any value is not entirely uppercase.
func Uppercase() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s != strings.ToUpper(s) {
					return false, w(i18n.T("validation.uppercase"))
				}
			}
			return true, []string{}
		},
	}
}

// UppercaseFn runs Uppercase only when the callback returns true.
func UppercaseFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Uppercase()) }

// StartsWith fails if any non-empty value does not begin with at least one of the given prefixes.
func StartsWith(prefixes ...string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				matched := false
				for _, p := range prefixes {
					if strings.HasPrefix(s, p) {
						matched = true
						break
					}
				}
				if !matched {
					return false, w(i18n.T("validation.starts_with", strings.Join(prefixes, ", ")))
				}
			}
			return true, []string{}
		},
	}
}

// StartsWithFn is the dynamic variant of StartsWith; resolves the prefix set per request.
func StartsWithFn(fn func(ctx ctxRules.ICtxRule) (prefixes []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			prefixes, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return StartsWith(prefixes...).ValidationCallback(ctx, value)
		},
	}
}

// DoesntStartWith fails if any non-empty value begins with one of the given prefixes.
func DoesntStartWith(prefixes ...string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				for _, p := range prefixes {
					if strings.HasPrefix(s, p) {
						return false, w(i18n.T("validation.doesnt_start_with", p))
					}
				}
			}
			return true, []string{}
		},
	}
}

// DoesntStartWithFn is the dynamic variant of DoesntStartWith; resolves the prefix set per request.
func DoesntStartWithFn(fn func(ctx ctxRules.ICtxRule) (prefixes []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			prefixes, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return DoesntStartWith(prefixes...).ValidationCallback(ctx, value)
		},
	}
}

// EndsWith fails if any non-empty value does not end with at least one of the given suffixes.
func EndsWith(suffixes ...string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				matched := false
				for _, sf := range suffixes {
					if strings.HasSuffix(s, sf) {
						matched = true
						break
					}
				}
				if !matched {
					return false, w(i18n.T("validation.ends_with", strings.Join(suffixes, ", ")))
				}
			}
			return true, []string{}
		},
	}
}

// EndsWithFn is the dynamic variant of EndsWith; resolves the suffix set per request.
func EndsWithFn(fn func(ctx ctxRules.ICtxRule) (suffixes []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			suffixes, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return EndsWith(suffixes...).ValidationCallback(ctx, value)
		},
	}
}

// DoesntEndWith fails if any non-empty value ends with one of the given suffixes.
func DoesntEndWith(suffixes ...string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				for _, sf := range suffixes {
					if strings.HasSuffix(s, sf) {
						return false, w(i18n.T("validation.doesnt_end_with", sf))
					}
				}
			}
			return true, []string{}
		},
	}
}

// DoesntEndWithFn is the dynamic variant of DoesntEndWith; resolves the suffix set per request.
func DoesntEndWithFn(fn func(ctx ctxRules.ICtxRule) (suffixes []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			suffixes, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return DoesntEndWith(suffixes...).ValidationCallback(ctx, value)
		},
	}
}

// Email fails if any non-empty value is not a valid RFC 5322 email address.
func Email() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := mail.ParseAddress(s); err != nil {
					return false, w(i18n.T("validation.email"))
				}
			}
			return true, []string{}
		},
	}
}

// EmailFn runs Email only when the callback returns true.
func EmailFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Email()) }

// In fails if any non-empty value is not in the allowed set.
func In(allowed []string) *Rule {
	set := collections.SetOf[string](allowed...)
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, v := range value {
				if v == "" {
					continue
				}
				if !set.Contains(v) {
					return false, w(i18n.T("validation.in", strings.Join(allowed, ", ")))
				}
			}
			return true, []string{}
		},
	}
}

// InFn is the dynamic variant of In. The callback returns the allowed set and
// whether the rule should run at all, both resolved per request from the live
// field context (model, request, sibling field values).
func InFn(fn func(ctx ctxRules.ICtxRule) (allowed []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			allowed, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			set := collections.SetOf[string](allowed...)
			for _, v := range value {
				if v == "" {
					continue
				}
				if !set.Contains(v) {
					return false, w(i18n.T("validation.in", strings.Join(allowed, ", ")))
				}
			}
			return true, []string{}
		},
	}
}

// NotIn fails if any non-empty value appears in the disallowed set.
func NotIn(disallowed []string) *Rule {
	set := collections.SetOf[string](disallowed...)
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, v := range value {
				if v == "" {
					continue
				}
				if set.Contains(v) {
					return false, w(i18n.T("validation.not_in", strings.Join(disallowed, ", ")))
				}
			}
			return true, []string{}
		},
	}
}

// NotInFn is the dynamic variant of NotIn. The callback returns the disallowed
// set and whether the rule should run.
func NotInFn(fn func(ctx ctxRules.ICtxRule) (disallowed []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			disallowed, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			set := collections.SetOf[string](disallowed...)
			for _, v := range value {
				if v == "" {
					continue
				}
				if set.Contains(v) {
					return false, w(i18n.T("validation.not_in", strings.Join(disallowed, ", ")))
				}
			}
			return true, []string{}
		},
	}
}

// Same fails if this field's values do not exactly match the values of the named other field.
func Same(other string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			ov, err := ctx.GetArr(other)
			if err != nil {
				logger.Error("Same rule error: failed to get other field value", "field", other, "error", err)
				return false, w(i18n.T("validation.general"))
			}
			if len(ov) != len(value) {
				return false, w(i18n.T("validation.same", other))
			}
			for i := range len(ov) {
				if ov[i] != value[i] {
					return false, w(i18n.T("validation.same", other))
				}
			}
			return true, []string{}
		},
	}
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func SameFn(fn func(ctx ctxRules.ICtxRule) (other string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			other, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return Same(other).ValidationCallback(ctx, value)
		},
	}
}

// IPAddress fails if any non-empty value is not a valid IPv4 or IPv6 address.
func IPAddress() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if ip := net.ParseIP(s); ip == nil {
					return false, w(i18n.T("validation.ip_address"))
				}
			}
			return true, []string{}
		},
	}
}

// IPAddressFn runs IPAddress only when the callback returns true.
func IPAddressFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, IPAddress()) }

// Json fails if any non-empty value is not valid JSON.
func Json() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				var js any
				if err := json.Unmarshal([]byte(s), &js); err != nil {
					return false, w(i18n.T("validation.json"))
				}
			}
			return true, []string{}
		},
	}
}

// JsonFn runs Json only when the callback returns true.
func JsonFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Json()) }
