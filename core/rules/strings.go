package rules

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/asosick/iridium/core/context"
)

// Alpha validates that each non-empty value consists only of A–Z or a–z letters.
func Alpha[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^[A-Za-z]+$`)
	return regexAll[Context](rx, "All values must contain only letters")
}

// AlphaNumeric validates that each non-empty value consists only of letters and digits.
func AlphaNumeric[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^[A-Za-z0-9]+$`)
	return regexAll[Context](rx, "All values must contain only letters and numbers")
}

// Email validates that each non-empty value matches a basic email pattern.
func Email[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return regexAll[Context](rx, "Please enter valid email addresses")
}

// In validates that every value appears in the allowed set (exact string match).
func In[Context context.CustomContext](allowed []string) ValidationCallback[Context] {
	set := map[string]struct{}{}
	for _, a := range allowed {
		set[a] = struct{}{}
	}
	return func(ctx Context, value []string) (bool, string) {
		for _, v := range value {
			if _, ok := set[v]; !ok {
				return false, "All values must be one of: " + strings.Join(allowed, ", ")
			}
		}
		return true, ""
	}
}

// NotIn validates that none of the values appear in the forbidden set.
func NotIn[Context context.CustomContext](forbidden []string) ValidationCallback[Context] {
	set := map[string]struct{}{}
	for _, a := range forbidden {
		set[a] = struct{}{}
	}
	return func(ctx Context, value []string) (bool, string) {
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
func Matches[Context context.CustomContext](pattern string, msg string) ValidationCallback[Context] {
	rx := regexp.MustCompile(pattern)
	return func(ctx Context, value []string) (bool, string) {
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
func URL[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^https?://`)
	return func(ctx Context, value []string) (bool, string) {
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
func UUID[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[1-5][a-fA-F0-9]{3}-[89abAB][a-fA-F0-9]{3}-[a-fA-F0-9]{12}$`)
	return regexAll[Context](rx, "Please enter valid UUIDs")
}

// ActiveURL validates a basic active-style URL: requires http(s):// scheme and a host.
func ActiveURL[Context context.CustomContext]() ValidationCallback[Context] { // basic URL + host
	re := regexp.MustCompile(`^https?://`)
	return func(ctx Context, v []string) (bool, string) {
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

// AlphaRule is a convenience alias for Alpha (kept for API parity).
func AlphaRule[Context context.CustomContext]() ValidationCallback[Context] { return Alpha[Context]() }

// AlphaDash validates that each non-empty value contains letters, hyphens, or underscores only.
func AlphaDash[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^[A-Za-z\-_]+$`)
	return regexAll[Context](rx, "Only letters, dashes and underscores")
}

// AlphaNumericRule is a convenience alias for AlphaNumeric (kept for API parity).
func AlphaNumericRule[Context context.CustomContext]() ValidationCallback[Context] {
	return AlphaNumeric[Context]()
}

// Ascii validates that each rune is ASCII and printable.
// Empty values are skipped.
func Ascii[Context context.CustomContext]() ValidationCallback[Context] {
	return printableSet[Context](func(r rune) {}, true, true)
}

// Confirmed validates that each non-empty value equals the first value of another field (e.g., password confirmation).
func Confirmed[Context context.CustomContext](other string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		ov, ok := get(ctx, other)
		if !ok {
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

// PasswordChecker is an injectable function that verifies the current user's password.
type PasswordChecker func(ctx any, plain string) bool

// CurrentPassword validates that each non-empty value passes the provided PasswordChecker.
func CurrentPassword[Context context.CustomContext](check PasswordChecker) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		panic("NOT IMPLEMENTED: CurrentPassword")
		for _, s := range v {
			if s == "" {
				continue
			}
			if !check(ctx, s) {
				return false, "Current password is invalid"
			}
		}
		return true, ""
	}
}

// DifferentField validates that each non-empty value differs from the first value of another field (string compare).
func DifferentField[Context context.CustomContext](other string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		ov, _ := get(ctx, other)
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
func DoesntStartWith[Context context.CustomContext](prefixes ...string) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func DoesntEndWith[Context context.CustomContext](suffixes ...string) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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

// EmailRule is a convenience alias for Email (kept for API parity).
func EmailRule[Context context.CustomContext]() ValidationCallback[Context] { return Email[Context]() }

// EndsWithRule validates that each non-empty value ends with at least one of the provided suffixes.
func EndsWithRule[Context context.CustomContext](suffixes ...string) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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

// Enum is a convenience alias for In using a provided list of allowed values.
func Enum[Context context.CustomContext](allowed []string) ValidationCallback[Context] {
	return In[Context](allowed)
}

// HexColor validates that each non-empty value matches #RGB, #RRGGBB, or #RRGGBBAA style hex color.
func HexColor[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^#(?:[A-Fa-f0-9]{3}|[A-Fa-f0-9]{6}|[A-Fa-fA-F0-9]{8})$`)
	return regexAll[Context](rx, "Invalid hex color")
}

// InRule is a convenience alias for In (kept for API parity).
func InRule[Context context.CustomContext](allowed []string) ValidationCallback[Context] {
	return In[Context](allowed)
}

// IPAddress validates that each non-empty value is either a valid IPv4 or IPv6 textual address.
func IPAddress[Context context.CustomContext]() ValidationCallback[Context] {
	ip4 := regexp.MustCompile(`^((25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)\.){3}(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)$`)
	ip6 := regexp.MustCompile(`^([0-9A-Fa-f]{0,4}:){2,7}[0-9A-Fa-f]{0,4}$`)
	return func(ctx Context, v []string) (bool, string) {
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

// JSONRule validates that each non-empty value is valid JSON (any JSON type).
func JSONRule[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func Lowercase[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func MACAddress[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^(?i:[0-9a-f]{2}([-:]))(?:[0-9a-f]{2}\1){4}[0-9a-f]{2}$`)
	return regexAll[Context](rx, "Invalid MAC address")
}

// NotRegexRule validates that each non-empty value does NOT match the provided regex pattern.
func NotRegexRule[Context context.CustomContext](pattern string, msg string) ValidationCallback[Context] {
	rx := regexp.MustCompile(pattern)
	return func(ctx Context, v []string) (bool, string) {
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
func SameField[Context context.CustomContext](other string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		ov, _ := get(ctx, other)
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
func StartsWithRule[Context context.CustomContext](prefixes ...string) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func Uppercase[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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

// URLRule is a convenience alias for URL (kept for API parity).
func URLRule[Context context.CustomContext]() ValidationCallback[Context] { return URL[Context]() }

// ULIDRule validates that each non-empty value is a valid ULID (26 Crockford Base32 chars),
// disallowing a leading 0 to avoid an all-zero timestamp segment.
func ULIDRule[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^[1-9A-HJKMNP-TV-Z][0-9A-HJKMNP-TV-Z]{25}$`)
	return regexAll[Context](rx, "Invalid ULID")
}

// UUIDRule is a convenience alias for UUID (kept for API parity).
func UUIDRule[Context context.CustomContext]() ValidationCallback[Context] { return UUID[Context]() }
