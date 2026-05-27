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

// Alpha validates that each non-empty value consists only of letters.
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

// AlphaNumeric validates that each non-empty value consists only of letters and digits.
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

// AlphaDash validates that values contain only letters, numbers, hyphens, or underscores.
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

// Ascii validates that each rune is ASCII and printable.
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

// DoesntEndWith validates that values do not end with any of the given suffixes.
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

// EndsWith validates that each non-empty value ends with at least one of the provided suffixes.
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

// Lowercase validates that values are entirely lowercase.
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

// Uppercase validates that values are entirely uppercase.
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

// Same validates that value equals another field's value.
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

// StartsWith validates that each non-empty value starts with at least one prefix.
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

// Email validates that each non-empty value matches a basic email pattern.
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

// In validates that every value appears in the allowed set.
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

// In validates that every value appears in the allowed set.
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

// DoesntStartWith validates that value does not start with any given prefixes.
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

// IPAddress validates that each non-empty value is a valid IPv4 or IPv6 address.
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

// Json validates that each non-empty value is valid JSON.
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

// --- Fn (dynamic) variants ---

// AlphaFn runs Alpha only when the callback returns true.
func AlphaFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Alpha()) }

// AlphaNumericFn runs AlphaNumeric only when the callback returns true.
func AlphaNumericFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule {
	return Conditional(fn, AlphaNumeric())
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func AlphaDashFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, AlphaDash()) }

// AsciiFn runs Ascii only when the callback returns true.
func AsciiFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Ascii()) }

// LowercaseFn runs Lowercase only when the callback returns true.
func LowercaseFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Lowercase()) }

// UppercaseFn runs Uppercase only when the callback returns true.
func UppercaseFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Uppercase()) }

// EmailFn runs Email only when the callback returns true.
func EmailFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Email()) }

// IPAddressFn runs IPAddress only when the callback returns true.
func IPAddressFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, IPAddress()) }

// JsonFn runs Json only when the callback returns true.
func JsonFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Json()) }

// StartsWithFn is the dynamic variant of StartsWith: the prefix set and whether
// the rule runs are resolved per request.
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

// DoesntStartWithFn is the dynamic variant of DoesntStartWith.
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

// EndsWithFn is the dynamic variant of EndsWith.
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

// DoesntEndWithFn is the dynamic variant of DoesntEndWith.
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

// SameFn is the dynamic variant of Same: the target field name and whether the
// rule runs are resolved per request.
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
