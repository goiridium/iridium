package util

import (
	"fmt"
	"strconv"
	"strings"
)

func BuildGridColsClass(cols map[string]int) string {
	classParts := make([]string, 0, 5)

	if len(cols) == 0 {
		return "grid-cols-1"
	}

	// Base (xs) columns
	if xs, exists := cols["xs"]; exists && xs > 0 {
		classParts = append(classParts, "grid-cols-"+strconv.Itoa(xs))
	}

	// Responsive variants
	breakpoints := []string{"sm", "md", "lg", "xl"}
	for _, bp := range breakpoints {
		if val, exists := cols[bp]; exists && val > 0 {
			classParts = append(classParts, fmt.Sprintf("%s:grid-cols-%d", bp, val))
		}
	}

	return strings.Join(classParts, " ")
}
