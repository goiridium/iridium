package fieldutil

import (
	"fmt"
	"hash/fnv"
	"regexp"
)

// nameToIdRe matches runs of characters that are not valid in an HTML id.
var nameToIdRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// SanitizeNameToID makes sure names users define are valid html ids
// For example when reaching through relationships using the '.' notation
// an id with a dot is not valid for HTML. So that's replaced with a '_'
func SanitizeNameToID(name string) string {
	return nameToIdRe.ReplaceAllString(name, "_")
}

// SanitizeKeyToID is SanitizeNameToID for a record's key, which can differ from
// another's in those characters alone: a key it changes ends in a hash of the
// whole.
func SanitizeKeyToID(key string) string {
	id := SanitizeNameToID(key)
	if id == key {
		return id
	}
	hash := fnv.New64a()
	hash.Write([]byte(key))
	return fmt.Sprintf("%s-%x", id, hash.Sum64())
}
