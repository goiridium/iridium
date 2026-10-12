package blocks

import (
	"strings"

	"github.com/a-h/templ"
)

// MergeClass returns base with the class in attrs added to it, and attrs
// without that class. An element with a class of its own that spreads user
// attributes would otherwise render a second class attribute, which the
// browser ignores. A class that isn't a string is left in attrs.
func MergeClass(base string, attrs templ.Attributes) (string, templ.Attributes) {
	class, ok := attrs["class"].(string)
	if !ok {
		return base, attrs
	}
	rest := make(templ.Attributes, len(attrs))
	for key, value := range attrs {
		if key != "class" {
			rest[key] = value
		}
	}
	class = strings.TrimSpace(class)
	switch {
	case class == "":
		return base, rest
	case base == "":
		return class, rest
	}
	return base + " " + class, rest
}
