package routes

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Slugify converts a page or route name into a URL-safe slug.
// Supports route parameters like /users/{id}/edit: parameter names are kept
// as written, since Param and PathValue look them up by that exact name, and
// a trailing "..." keeps a catch-all parameter. A "{$}" segment is dropped: a
// page at the root is registered to match the root exactly.
func Slugify(input string) string {
	input = strings.TrimSpace(input)

	if input == "" {
		return ""
	}

	var out strings.Builder
	out.Grow(len(input))

	lastWasDash := false
	lastWasSlash := false

	for i := 0; i < len(input); {
		if input[i] == '{' {
			if end := strings.IndexByte(input[i:], '}'); end > 0 {
				if name := routeParameterName(input[i+1 : i+end]); name != "" {
					out.WriteString("{" + name + "}")
					lastWasDash = false
					lastWasSlash = false
				}
				i += end + 1
				continue
			}
		}

		r, size := utf8.DecodeRuneInString(input[i:])
		i += size
		r = unicode.ToLower(r)

		switch {
		case r == '{':
			out.WriteRune('{')
			lastWasDash = false
			lastWasSlash = false

		case r == '}':
			out.WriteRune('}')
			lastWasDash = false
			lastWasSlash = false

		case r == '/':
			if !lastWasSlash {
				out.WriteRune('/')
				lastWasSlash = true
			}
			lastWasDash = false

		case unicode.IsLetter(r) || unicode.IsDigit(r):
			out.WriteRune(r)
			lastWasDash = false
			lastWasSlash = false

		case r == ' ' || r == '_' || r == '-':
			if lastWasDash || lastWasSlash {
				continue
			}
			out.WriteRune('-')
			lastWasDash = true

		// Drop everything else
		default:
			continue
		}
	}

	result := out.String()
	result = strings.TrimRight(result, "/")
	if !strings.HasPrefix(result, "/") {
		result = "/" + result
	}
	return result
}

// routeParameterName keeps the characters net/http accepts in a wildcard
// name (letters, digits, underscores) and a trailing "..." for a catch-all.
func routeParameterName(raw string) string {
	raw = strings.TrimSpace(raw)
	catchAll := strings.HasSuffix(raw, "...")
	raw = strings.TrimSuffix(raw, "...")

	var name strings.Builder
	for _, r := range raw {
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			name.WriteRune(r)
		}
	}
	if name.Len() == 0 {
		return ""
	}
	if catchAll {
		name.WriteString("...")
	}
	return name.String()
}
