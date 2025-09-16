package util

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// DefaultSpan Default to full width of the form if no xs is specified
const DefaultSpan = 1

func BuildColumnSpanAttrs(spans map[string]int) templ.Attributes {
	attrs := templ.Attributes{}

	classParts := make([]string, 0, 5)

	// Base (xs) span
	if xs, exists := spans["xs"]; exists && xs > 0 {
		classParts = append(classParts, "col-span-"+strconv.Itoa(xs))
	} else {
		classParts = append(classParts, "col-span-"+strconv.Itoa(DefaultSpan))
	}

	// Responsive variants
	breakpoints := []string{"sm", "md", "lg", "xl"}
	for _, bp := range breakpoints {
		if val, exists := spans[bp]; exists && val > 0 {
			classParts = append(classParts, fmt.Sprintf("%s:col-span-%d", bp, val))
		}
	}

	attrs["class"] = strings.Join(classParts, " ")
	return attrs
}
