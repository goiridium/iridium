package blocks

import (
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/logger"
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

// WithoutOwnAttribute returns attrs without name, an attribute the element
// renders itself, such as its Alpine component's x-data: an element keeps one
// copy of an attribute, so the user's would either be ignored or replace
// Iridium's. Passing one asserts, naming the element.
func WithoutOwnAttribute(attrs templ.Attributes, name, element string) templ.Attributes {
	if _, ok := attrs[name]; !ok {
		return attrs
	}
	logger.Assert("%s renders its own %s attribute, so the %s in its Attributes is dropped: put yours on an element inside or around it", element, name, name)
	rest := make(templ.Attributes, len(attrs))
	for key, value := range attrs {
		if key != name {
			rest[key] = value
		}
	}
	return rest
}
