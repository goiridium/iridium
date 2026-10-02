package table

import "github.com/iridiumgo/iridium/core/security/csp"

// alpineKey quotes a column key as a string for an Alpine expression, so a
// key with a quote or a backslash stays one string.
func alpineKey(key string) string {
	quoted, err := csp.AlpineJSON(key)
	if err != nil {
		return `""`
	}
	return quoted
}
