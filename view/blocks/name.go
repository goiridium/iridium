package blocks

import "github.com/a-h/templ"

// HasName reports whether the app's own attributes name an element for
// assistive technology.
func HasName(attributes templ.Attributes) bool {
	for _, name := range []string{"aria-label", ":aria-label", "x-bind:aria-label", "aria-labelledby"} {
		if _, ok := attributes[name]; ok {
			return true
		}
	}
	return false
}
