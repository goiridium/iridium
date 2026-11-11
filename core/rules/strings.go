package rules

import (
	"encoding/json"
	"net"
	"net/mail"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"unicode"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxRules"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
)

// Alpha fails if any non-empty value contains a character that is not a letter (a-z, A-Z).
func Alpha() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if strings.IndexFunc(s, func(c rune) bool {
					return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'))
				}) != -1 {
					return NewValidationError(i18n.T(ctx, "validation.alpha"))
				}
			}
			return nil
		},
	}
}

// AlphaFn runs Alpha only when the callback returns true.
func AlphaFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Alpha()) }

// AlphaNumeric fails if any non-empty value contains a character that is not a letter or digit.
func AlphaNumeric() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if strings.IndexFunc(s, func(c rune) bool {
					return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'))
				}) != -1 {
					return NewValidationError(i18n.T(ctx, "validation.alpha_numeric"))
				}
			}
			return nil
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
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if strings.IndexFunc(s, func(c rune) bool {
					return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_')
				}) != -1 {
					return NewValidationError(i18n.T(ctx, "validation.alpha_dash"))
				}
			}
			return nil
		},
	}
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func AlphaDashFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, AlphaDash()) }

// Regex fails if any non-empty value does not match the supplied regular expression.
// Use anchors when the entire value must match, such as ^[A-Za-z-]+$. An
// invalid pattern is logged and fails every non-empty value.
func Regex(pattern string) *Rule {
	return regexRule("rules.Regex", pattern, true)
}

// RegexFn is the dynamic variant of Regex; resolves the pattern per request.
// Unlikely to cause issues, we only cache one for users. They can implement their own custom rule callback for more control.
func RegexFn(fn func(ctx ctxRules.ICtxRule) (pattern string, run bool)) *Rule {
	return dynamicRegexRule("rules.RegexFn", fn, true)
}

// NotRegex fails if any non-empty value matches the supplied regular
// expression: the reverse of Regex, for a format a value must not have. An
// invalid pattern is logged and fails every non-empty value.
func NotRegex(pattern string) *Rule {
	return regexRule("rules.NotRegex", pattern, false)
}

// NotRegexFn is the dynamic variant of NotRegex; resolves the pattern per request.
func NotRegexFn(fn func(ctx ctxRules.ICtxRule) (pattern string, run bool)) *Rule {
	return dynamicRegexRule("rules.NotRegexFn", fn, false)
}

// regexRule passes a value whose match against pattern is want.
func regexRule(name, pattern string, want bool) *Rule {
	re, compileErr := regexp.Compile(pattern)
	if compileErr != nil {
		logger.Error("%s: invalid pattern %q, every non-empty value will fail: %v", name, pattern, compileErr)
	}
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			return regexValidation(ctx, value, re, compileErr, want)
		},
	}
}

// dynamicRegexRule is regexRule with the pattern resolved per request.
func dynamicRegexRule(name string, fn func(ctx ctxRules.ICtxRule) (pattern string, run bool), want bool) *Rule {
	var cache struct {
		sync.Mutex
		pattern string
		re      *regexp.Regexp
		err     error
		valid   bool
	}

	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			pattern, run := fn(ctx)
			if !run {
				return nil
			}

			cache.Lock()
			if !cache.valid || cache.pattern != pattern {
				cache.pattern = pattern
				cache.re, cache.err = regexp.Compile(pattern)
				cache.valid = true
				if cache.err != nil {
					logger.Error("%s: invalid pattern %q, every non-empty value will fail: %v", name, pattern, cache.err)
				}
			}
			re, compileErr := cache.re, cache.err
			cache.Unlock()

			return regexValidation(ctx, value, re, compileErr, want)
		},
	}
}

func regexValidation(ctx ctxRules.ICtxRule, value []string, re *regexp.Regexp, compileErr error, want bool) error {
	for _, s := range value {
		if s == "" {
			continue
		}
		if compileErr != nil || re.MatchString(s) != want {
			if want {
				return NewValidationError(i18n.T(ctx, "validation.regex"))
			}
			return NewValidationError(i18n.T(ctx, "validation.not_regex"))
		}
	}
	return nil
}

// Ascii fails if any byte in any value exceeds the ASCII range (> 127).
func Ascii() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				for i := 0; i < len(s); i++ {
					if s[i] > unicode.MaxASCII {
						return NewValidationError(i18n.T(ctx, "validation.ascii"))
					}
				}
			}
			return nil
		},
	}
}

// AsciiFn runs Ascii only when the callback returns true.
func AsciiFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Ascii()) }

// Lowercase fails if any value is not entirely lowercase.
func Lowercase() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s != strings.ToLower(s) {
					return NewValidationError(i18n.T(ctx, "validation.lowercase"))
				}
			}
			return nil
		},
	}
}

// LowercaseFn runs Lowercase only when the callback returns true.
func LowercaseFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Lowercase()) }

// Uppercase fails if any value is not entirely uppercase.
func Uppercase() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s != strings.ToUpper(s) {
					return NewValidationError(i18n.T(ctx, "validation.uppercase"))
				}
			}
			return nil
		},
	}
}

// UppercaseFn runs Uppercase only when the callback returns true.
func UppercaseFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Uppercase()) }

// StartsWith fails if any non-empty value does not begin with at least one of the given prefixes.
func StartsWith(prefixes ...string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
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
					return NewValidationError(i18n.T(ctx, "validation.starts_with", summarizeList(prefixes)))
				}
			}
			return nil
		},
	}
}

// StartsWithFn is the dynamic variant of StartsWith; resolves the prefix set per request.
func StartsWithFn(fn func(ctx ctxRules.ICtxRule) (prefixes []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			prefixes, run := fn(ctx)
			if !run {
				return nil
			}
			return StartsWith(prefixes...).ValidationCallback(ctx, value)
		},
	}
}

// DoesntStartWith fails if any non-empty value begins with one of the given prefixes.
func DoesntStartWith(prefixes ...string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				for _, p := range prefixes {
					if strings.HasPrefix(s, p) {
						return NewValidationError(i18n.T(ctx, "validation.doesnt_start_with", p))
					}
				}
			}
			return nil
		},
	}
}

// DoesntStartWithFn is the dynamic variant of DoesntStartWith; resolves the prefix set per request.
func DoesntStartWithFn(fn func(ctx ctxRules.ICtxRule) (prefixes []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			prefixes, run := fn(ctx)
			if !run {
				return nil
			}
			return DoesntStartWith(prefixes...).ValidationCallback(ctx, value)
		},
	}
}

// EndsWith fails if any non-empty value does not end with at least one of the given suffixes.
func EndsWith(suffixes ...string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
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
					return NewValidationError(i18n.T(ctx, "validation.ends_with", summarizeList(suffixes)))
				}
			}
			return nil
		},
	}
}

// EndsWithFn is the dynamic variant of EndsWith; resolves the suffix set per request.
func EndsWithFn(fn func(ctx ctxRules.ICtxRule) (suffixes []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			suffixes, run := fn(ctx)
			if !run {
				return nil
			}
			return EndsWith(suffixes...).ValidationCallback(ctx, value)
		},
	}
}

// DoesntEndWith fails if any non-empty value ends with one of the given suffixes.
func DoesntEndWith(suffixes ...string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				for _, sf := range suffixes {
					if strings.HasSuffix(s, sf) {
						return NewValidationError(i18n.T(ctx, "validation.doesnt_end_with", sf))
					}
				}
			}
			return nil
		},
	}
}

// DoesntEndWithFn is the dynamic variant of DoesntEndWith; resolves the suffix set per request.
func DoesntEndWithFn(fn func(ctx ctxRules.ICtxRule) (suffixes []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			suffixes, run := fn(ctx)
			if !run {
				return nil
			}
			return DoesntEndWith(suffixes...).ValidationCallback(ctx, value)
		},
	}
}

// Email fails if any non-empty value is not a bare RFC 5322 email address.
// The forms a mail header allows around one (a display name, angle
// brackets, a comment, surrounding spaces) fail too, as in a browser's email
// input: the value is stored and used as the address itself.
func Email() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if address, err := mail.ParseAddress(s); err != nil || address.Name != "" || address.Address != s {
					return NewValidationError(i18n.T(ctx, "validation.email"))
				}
			}
			return nil
		},
	}
}

// EmailFn runs Email only when the callback returns true.
func EmailFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Email()) }

// URL fails if any non-empty value is not an absolute URL with a host whose
// scheme is one of schemes (http and https when none are given), compared
// regardless of case. A space at either end or a control character anywhere
// fails too: browsers drop them from a link, so " javascript:..." or
// "java\tscript:..." would still run as script.
func URL(schemes ...string) *Rule {
	if len(schemes) == 0 {
		schemes = []string{"http", "https"}
	}
	allowed := make(map[string]bool, len(schemes))
	for _, scheme := range schemes {
		allowed[strings.ToLower(scheme)] = true
	}
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !isAbsoluteURL(s, allowed) {
					return NewValidationError(i18n.T(ctx, "validation.url"))
				}
			}
			return nil
		},
	}
}

// HexColor fails if any non-empty value is not a colour written as # and six
// hexadecimal digits (#1e90ff), the format a colour input sends.
func HexColor() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !isHexColor(s) {
					return NewValidationError(i18n.T(ctx, "validation.hex_color"))
				}
			}
			return nil
		},
	}
}

// HexColorFn runs HexColor only when the callback returns true.
func HexColorFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, HexColor()) }

func isHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for _, c := range s[1:] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// URLFn runs URL only when the callback returns true.
func URLFn(fn func(ctx ctxRules.ICtxRule) bool, schemes ...string) *Rule {
	return Conditional(fn, URL(schemes...))
}

func isAbsoluteURL(s string, schemes map[string]bool) bool {
	if strings.TrimSpace(s) != s || strings.ContainsFunc(s, unicode.IsControl) {
		return false
	}
	u, err := url.Parse(s)
	if err != nil || u.Opaque != "" || u.Hostname() == "" {
		return false
	}
	return schemes[strings.ToLower(u.Scheme)]
}

// In fails if any non-empty value is not in the allowed set.
func In(allowed []string) *Rule {
	set := collections.SetOf[string](allowed...)
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, v := range value {
				if v == "" {
					continue
				}
				if !set.Contains(v) {
					return NewValidationError(i18n.T(ctx, "validation.in", summarizeList(allowed)))
				}
			}
			return nil
		},
	}
}

// InFn is the dynamic variant of In. The callback returns the allowed set and
// whether the rule should run at all, both resolved per request from the live
// field context (model, request, sibling field values).
func InFn(fn func(ctx ctxRules.ICtxRule) (allowed []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			allowed, run := fn(ctx)
			if !run {
				return nil
			}
			set := collections.SetOf[string](allowed...)
			for _, v := range value {
				if v == "" {
					continue
				}
				if !set.Contains(v) {
					return NewValidationError(i18n.T(ctx, "validation.in", summarizeList(allowed)))
				}
			}
			return nil
		},
	}
}

// NotIn fails if any non-empty value appears in the disallowed set.
func NotIn(disallowed []string) *Rule {
	set := collections.SetOf[string](disallowed...)
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, v := range value {
				if v == "" {
					continue
				}
				if set.Contains(v) {
					return NewValidationError(i18n.T(ctx, "validation.not_in", summarizeList(disallowed)))
				}
			}
			return nil
		},
	}
}

// NotInFn is the dynamic variant of NotIn. The callback returns the disallowed
// set and whether the rule should run.
func NotInFn(fn func(ctx ctxRules.ICtxRule) (disallowed []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			disallowed, run := fn(ctx)
			if !run {
				return nil
			}
			set := collections.SetOf[string](disallowed...)
			for _, v := range value {
				if v == "" {
					continue
				}
				if set.Contains(v) {
					return NewValidationError(i18n.T(ctx, "validation.not_in", summarizeList(disallowed)))
				}
			}
			return nil
		},
	}
}

// Same fails if this field's values do not exactly match the values of the named other field.
func Same(other string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			ov, err := ctx.GetArr(other)
			if err != nil {
				logger.Error("Same rule: failed to get the value of field %q: %v", other, err)
				return NewValidationError(i18n.T(ctx, "validation.general"))
			}
			if len(ov) != len(value) {
				return NewValidationError(i18n.T(ctx, "validation.same", fieldLabel(ctx, other)))
			}
			for i := range len(ov) {
				if ov[i] != value[i] {
					return NewValidationError(i18n.T(ctx, "validation.same", fieldLabel(ctx, other)))
				}
			}
			return nil
		},
	}
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func SameFn(fn func(ctx ctxRules.ICtxRule) (other string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			other, run := fn(ctx)
			if !run {
				return nil
			}
			return Same(other).ValidationCallback(ctx, value)
		},
	}
}

// IPAddress fails if any non-empty value is not a valid IPv4 or IPv6 address.
func IPAddress() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if ip := net.ParseIP(s); ip == nil {
					return NewValidationError(i18n.T(ctx, "validation.ip_address"))
				}
			}
			return nil
		},
	}
}

// IPAddressFn runs IPAddress only when the callback returns true.
func IPAddressFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, IPAddress()) }

// IPAddressWithPort fails if any non-empty value is not a valid IP address with a port.
func IPAddressWithPort() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := netip.ParseAddrPort(s); err != nil {
					return NewValidationError(i18n.T(ctx, "validation.ip_address_with_port"))
				}
			}
			return nil
		},
	}
}

// IPAddressWithPortFn runs IPAddressWithPort only when the callback returns true.
func IPAddressWithPortFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule {
	return Conditional(fn, IPAddressWithPort())
}

// JSON fails if any non-empty value is not valid JSON.
func JSON() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				var js any
				if err := json.Unmarshal([]byte(s), &js); err != nil {
					return NewValidationError(i18n.T(ctx, "validation.json"))
				}
			}
			return nil
		},
	}
}

// JSONFn runs JSON only when the callback returns true.
func JSONFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, JSON()) }
