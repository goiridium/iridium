package routes

import (
	"strings"
	"unicode"
)

// Slugify converts a page or route name into a URL-safe slug.
// Supports route parameters like /users/{id}/edit
func Slugify(input string) string {
	input = strings.TrimSpace(strings.ToLower(input))

	if input == "" {
		return ""
	}

	var out strings.Builder
	out.Grow(len(input))

	lastWasDash := false
	lastWasSlash := false

	for _, r := range input {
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
