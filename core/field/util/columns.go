package util

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core/field"
)

// DefaultSpan Default to full width of the form if no xs is specified
const DefaultSpan = 1

func BuildColumnSpanAttrs(spans map[string]int) string {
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

	return strings.Join(classParts, " ")
}

func ConstrainColumnSpansArr(limited map[string]int, fields []field.IField) {
	for _, f := range fields {
		ContainColumnSpans(limited, f)
	}
}

func ContainColumnSpans(limited map[string]int, fields field.IField) {
	for key, val := range fields.GetColumnSpan() {
		minSpan, maxSpan := limited[key], limited[key]
		if val > maxSpan {
			fields.SetColumnSpan(map[string]int{key: maxSpan})
		} else if val < minSpan {
			fields.SetColumnSpan(map[string]int{key: minSpan})
		}
	}
}
