package util

import (
	"fmt"
	"strconv"

	"github.com/a-h/templ"
)

func BuildColumnSpanAttrs(spans map[string]int, formColumns int) templ.Attributes {
	attrs := templ.Attributes{}

	// Default to full width of the form if no xs is specified
	defaultSpan := formColumns

	// Always set base span
	if xs, exists := spans["xs"]; exists && xs > 0 {
		attrs["data-col-span"] = strconv.Itoa(xs)
	} else {
		attrs["data-col-span"] = strconv.Itoa(defaultSpan)
	}

	// Add responsive variants only if they exist
	breakpoints := []string{"sm", "md", "lg", "xl"}
	for _, bp := range breakpoints {
		if val, exists := spans[bp]; exists && val > 0 {
			attrs[fmt.Sprintf("data-col-span-%s", bp)] = strconv.Itoa(val)
		}
	}

	return attrs
}
