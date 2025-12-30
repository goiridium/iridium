package rules

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

// Alpha validates that each non-empty value consists only of A–Z or a–z letters.
func Alpha[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^[A-Za-z]+$`)
	return regexAll[M](rx, "All values must contain only letters")
}

// AlphaNumeric validates that each non-empty value consists only of letters and digits.
func AlphaNumeric[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^[A-Za-z0-9]+$`)
	return regexAll[M](rx, "All values must contain only letters and numbers")
}

// Email validates that each non-empty value matches a basic email pattern.
func Email[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return regexAll[M](rx, "Please enter valid email addresses")
}

// In validates that every value appears in the allowed set (exact string match).
func In[M core.Model](allowed []string) ValidationCallback[M] {
	set := map[string]struct{}{}
	for _, a := range allowed {
		set[a] = struct{}{}
	}
	return func(ctx *ctxPage.FieldContext[M], value []string) (bool, string) {
		for _, v := range value {
			if _, ok := set[v]; !ok {
				return false, "All values must be one of: " + strings.Join(allowed, ", ")
			}
		}
		return true, ""
	}
}

// NotIn validates that none of the values appear in the forbidden set.
func NotIn[M core.Model](forbidden []string) ValidationCallback[M] {
	set := map[string]struct{}{}
	for _, a := range forbidden {
		set[a] = struct{}{}
	}
	return func(ctx *ctxPage.FieldContext[M], value []string) (bool, string) {
		for _, v := range value {
			if _, ok := set[v]; ok {
				return false, "This value is not allowed"
			}
		}
		return true, ""
	}
}

// Matches validates that each non-empty value matches the provided regex pattern.
// If msg is empty, "Invalid format" is used on failure.
func Matches[M core.Model](pattern string, msg string) ValidationCallback[M] {
	rx := regexp.MustCompile(pattern)
	return func(ctx *ctxPage.FieldContext[M], value []string) (bool, string) {
		for _, v := range value {
			if v == "" {
				continue
			}
			if !rx.MatchString(v) {
				if msg == "" {
					return false, "Invalid format"
				}
				return false, msg
			}
		}
		return true, ""
	}
}

// URL validates that each non-empty value starts with http(s):// and has a host component.
func URL[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^https?://`)
	return func(ctx *ctxPage.FieldContext[M], value []string) (bool, string) {
		for _, v := range value {
			if v == "" {
				continue
			}
			if !rx.MatchString(v) {
				return false, "Please enter valid URLs"
			}
			u, err := url.Parse(v)
			if err != nil || u.Host == "" {
				return false, "Please enter valid URLs"
			}
		}
		return true, ""
	}
}

// UUID validates that each non-empty value matches a canonical UUID (versions 1–5) format.
func UUID[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[1-5][a-fA-F0-9]{3}-[89abAB][a-fA-F0-9]{3}-[a-fA-F0-9]{12}$`)
	return regexAll[M](rx, "Please enter valid UUIDs")
}

// ActiveURL validates a basic active-style URL: requires http(s):// scheme and a host.
func ActiveURL[M core.Model]() ValidationCallback[M] { // basic URL + host
	re := regexp.MustCompile(`^https?://`)
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if !re.MatchString(s) {
				return false, "Invalid URL"
			}
			u, err := url.Parse(s)
			if err != nil || u.Host == "" {
				return false, "Invalid URL"
			}
		}
		return true, ""
	}
}

// AlphaDash validates that each non-empty value contains letters, hyphens, or underscores only.
func AlphaDash[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^[A-Za-z\-_]+$`)
	return regexAll[M](rx, "Only letters, dashes and underscores")
}

// Ascii validates that each rune is ASCII and printable.
// Empty values are skipped.
func Ascii[M core.Model]() ValidationCallback[M] {
	return printableSet[M](func(r rune) {}, true, true)
}

// Confirmed validates that each non-empty value equals the first value of another field (e.g., password confirmation).
func Confirmed[M core.Model](other string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		ov, err := ctx.GetArr(other)
		if err != nil {
			return true, ""
		}
		for _, s := range v {
			if s == "" {
				continue
			}
			if len(ov) == 0 || s != ov[0] {
				return false, "Confirmation does not match"
			}
		}
		return true, ""
	}
}

// // PasswordChecker is an injectable function that verifies the current user's password.
// type PasswordChecker func(ctx any, plain string) bool
//
// // CurrentPassword validates that each non-empty value passes the provided PasswordChecker.
// func CurrentPassword[M core.Model](check PasswordChecker) ValidationCallback[M] {
// 	return func(ctx *page.FieldContext[M], v []string) (bool, string) {
// 		panic("NOT IMPLEMENTED: CurrentPassword")
// 		for _, s := range v {
// 			if s == "" {
// 				continue
// 			}
// 			if !check(ctx, s) {
// 				return false, "Current password is invalid"
// 			}
// 		}
// 		return true, ""
// 	}
// }

// DifferentField validates that each non-empty value differs from the first value of another field (string compare).
func DifferentField[M core.Model](other string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		ov, _ := ctx.GetArr(other)
		ref := ""
		if len(ov) > 0 {
			ref = ov[0]
		}
		for _, s := range v {
			if s == "" {
				continue
			}
			if s == ref {
				return false, "Must be different from " + other
			}
		}
		return true, ""
	}
}

// DoesntStartWith validates that none of the non-empty values start with any of the given prefixes.
func DoesntStartWith[M core.Model](prefixes ...string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			for _, p := range prefixes {
				if strings.HasPrefix(s, p) {
					return false, "Must not start with " + p
				}
			}
		}
		return true, ""
	}
}

// DoesntEndWith validates that none of the non-empty values end with any of the given suffixes.
func DoesntEndWith[M core.Model](suffixes ...string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			for _, sf := range suffixes {
				if strings.HasSuffix(s, sf) {
					return false, "Must not end with " + sf
				}
			}
		}
		return true, ""
	}
}

// EndsWith validates that each non-empty value ends with at least one of the provided suffixes.
func EndsWith[M core.Model](suffixes ...string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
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
				return false, "Must end with one of allowed suffixes"
			}
		}
		return true, ""
	}
}

// HexColor validates that each non-empty value matches #RGB, #RRGGBB, or #RRGGBBAA style hex color.
func HexColor[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^#(?:[A-Fa-f0-9]{3}|[A-Fa-f0-9]{6}|[A-Fa-fA-F0-9]{8})$`)
	return regexAll[M](rx, "Invalid hex color")
}

// IPAddress validates that each non-empty value is either a valid IPv4 or IPv6 textual address.
func IPAddress[M core.Model]() ValidationCallback[M] {
	ip4 := regexp.MustCompile(`^((25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)\.){3}(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)$`)
	ip6 := regexp.MustCompile(`^([0-9A-Fa-f]{0,4}:){2,7}[0-9A-Fa-f]{0,4}$`)
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if !(ip4.MatchString(s) || ip6.MatchString(s)) {
				return false, "Invalid IP address"
			}
		}
		return true, ""
	}
}

// Json validates that each non-empty value is valid JSON (any JSON type).
func Json[M core.Model]() ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			var js any
			if err := json.Unmarshal([]byte(s), &js); err != nil {
				return false, "Invalid JSON"
			}
		}
		return true, ""
	}
}

// Lowercase validates that each non-empty value equals its lowercase version.
func Lowercase[M core.Model]() ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if s != strings.ToLower(s) {
				return false, "Must be lowercase"
			}
		}
		return true, ""
	}
}

// MACAddress validates that each non-empty value is a valid MAC address (common hex-byte forms).
func MACAddress[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^(?i:[0-9a-f]{2}([-:]))(?:[0-9a-f]{2}\1){4}[0-9a-f]{2}$`)
	return regexAll[M](rx, "Invalid MAC address")
}

// NotRegexRule validates that each non-empty value does NOT match the provided regex pattern.
func NotRegexRule[M core.Model](pattern string, msg string) ValidationCallback[M] {
	rx := regexp.MustCompile(pattern)
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if rx.MatchString(s) {
				return false, msg
			}
		}
		return true, ""
	}
}

// SameField validates that each non-empty value equals the first value of another field (string compare).
func SameField[M core.Model](other string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		ov, _ := ctx.GetArr(other)
		ref := ""
		if len(ov) > 0 {
			ref = ov[0]
		}
		for _, s := range v {
			if s == "" {
				continue
			}
			if s != ref {
				return false, "Must match " + other
			}
		}
		return true, ""
	}
}

// StartsWithRule validates that each non-empty value starts with at least one of the provided prefixes.
func StartsWithRule[M core.Model](prefixes ...string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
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
				return false, "Must start with one of allowed prefixes"
			}
		}
		return true, ""
	}
}

// Uppercase validates that each non-empty value equals its uppercase version.
func Uppercase[M core.Model]() ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if s != strings.ToUpper(s) {
				return false, "Must be uppercase"
			}
		}
		return true, ""
	}
}

// ULID validates that each non-empty value is a valid ULID (26 Crockford Base32 chars),
// disallowing a leading 0 to avoid an all-zero timestamp segment.
func ULID[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^[1-9A-HJKMNP-TV-Z][0-9A-HJKMNP-TV-Z]{25}$`)
	return regexAll[M](rx, "Invalid ULID")
}
