package fieldUtil

import "regexp"

// nameToIdRe matches runs of characters that are not valid in an HTML id.
var nameToIdRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// SanitizeNameToID makes sure names users define are valid html ids
// For example when reaching through relationships using the '.' notation
// an id with a dot is not valid for HTML. So that's replaced with a '_'
func SanitizeNameToID(name string) string {
	return nameToIdRe.ReplaceAllString(name, "_")
}
