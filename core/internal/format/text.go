package format

import "strings"

// Limit cuts value to at most n characters, the last of them an ellipsis,
// and reports whether it cut anything.
func Limit(value string, n int) (string, bool) {
	if n <= 0 {
		return value, false
	}
	runes := []rune(value)
	if len(runes) <= n {
		return value, false
	}
	if n == 1 {
		return "…", true
	}
	return strings.TrimRight(string(runes[:n-1]), " ") + "…", true
}
