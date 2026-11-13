package filters

import "github.com/goiridium/iridium/core/security/csp"

// alpineKey quotes a filter key as a string for an Alpine expression, so a
// key with a dot, a quote or a backslash stays one string (a hand-written
// 'key' or filters.key broke on those).
func alpineKey(key string) string {
	quoted, err := csp.AlpineJSON(key)
	if err != nil {
		return `""`
	}
	return quoted
}
