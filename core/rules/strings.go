package rules

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

// Alpha validates that each non-empty value consists only of letters.
func Alpha() *Rule {
	rx := regexp.MustCompile(`^[A-Za-z]+$`)
	return regexAll(rx, i18n.T("validation.alpha"))
}

// AlphaNumeric validates that each non-empty value consists only of letters and digits.
func AlphaNumeric() *Rule {
	rx := regexp.MustCompile(`^[A-Za-z0-9]+$`)
	return regexAll(rx, i18n.T("validation.alpha_numeric"))
}

// AlphaDash validates that values contain only letters, hyphens, or underscores.
func AlphaDash() *Rule {
	rx := regexp.MustCompile(`^[A-Za-z\-_]+$`)
	return regexAll(rx, i18n.T("validation.alpha_dash"))
}

// Ascii validates that each rune is ASCII and printable.
func Ascii() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				for _, r := range s {
					if r > unicode.MaxASCII || !unicode.IsPrint(r) {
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
			ov, _ := ctx.GetArr(other)
			ref := ""
			if len(ov) > 0 {
				ref = ov[0]
			}
			for _, s := range value {
				if s != ref {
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
	rx := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return regexAll(rx, i18n.T("validation.email"))
}

// In validates that every value appears in the allowed set.
func In(allowed []string) *Rule {
	set := make(map[string]struct{}, len(allowed))
	for _, a := range allowed {
		set[a] = struct{}{}
	}
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, v := range value {
				if v == "" {
					continue
				}
				if _, ok := set[v]; !ok {
					return false, w(i18n.T("validation.in", strings.Join(allowed, ", ")))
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
	ip4 := regexp.MustCompile(`^((25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)\.){3}(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)$`)
	ip6 := regexp.MustCompile(`^([0-9A-Fa-f]{0,4}:){2,7}[0-9A-Fa-f]{0,4}$`)
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !(ip4.MatchString(s) || ip6.MatchString(s)) {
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
