package fieldUtil

import "regexp"

// SanitizeNameToId makes sure names users define are valid html ids
// For example when reaching through relationships using the '.' notation
// an id with a dot is not valid for HTML. So that's replaced with a '_'
func SanitizeNameToId(name string) string {
	re := regexp.MustCompile(`[^a-zA-Z0-9_-]+`)
	return re.ReplaceAllString(name, "_")
}
