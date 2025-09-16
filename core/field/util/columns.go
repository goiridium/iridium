package util

import (
	"fmt"
	"strconv"

	"github.com/a-h/templ"
)

// DefaultSpan Default to full width of the form if no xs is specified
const DefaultSpan = 1

func BuildColumnSpanAttrs(spans map[string]int, formColumns int) templ.Attributes {
	attrs := templ.Attributes{}

	// Always set base span
	if xs, exists := spans["xs"]; exists && xs > 0 {
		attrs["data-col-span"] = strconv.Itoa(min(xs, formColumns))
	} else {
		attrs["data-col-span"] = strconv.Itoa(min(DefaultSpan, formColumns))
	}

	// Add responsive variants only if they exist
	breakpoints := []string{"sm", "md", "lg", "xl"}
	for _, bp := range breakpoints {
		if val, exists := spans[bp]; exists && val > 0 {
			attrs[fmt.Sprintf("data-col-span-%s", bp)] = strconv.Itoa(min(val, formColumns))
		}
	}
	return attrs
}
