package layout

import "github.com/iridiumgo/iridium/core/logger"

type HasColumnSpan interface {
	GetColumnSpan() map[string]int
	SetColumnSpan(columnSpan map[string]int)
}

const DefaultSpan = 2
const MaxSpan = 30

var breakpoints = []string{"xs", "sm", "md", "lg", "xl", "2xl"}

func ColumnSpanFixed(columns int) map[string]int {
	return map[string]int{
		"xs":  columns,
		"sm":  columns,
		"md":  columns,
		"lg":  columns,
		"xl":  columns,
		"2xl": columns,
	}
}

// AssertColumnSpanFull ensures all breakpoints are defined, cascading values from smaller to larger breakpoints
func AssertColumnSpanFull(columns map[string]int) map[string]int {
	result := make(map[string]int)
	lastVal := DefaultSpan

	for _, bp := range breakpoints {
		if val, exists := columns[bp]; exists {
			lastVal = val
		}
		result[bp] = lastVal
	}

	return result
}

func ConstrainColumnSpansArr(limited map[string]int, fields []HasColumnSpan) {
	for _, f := range fields {
		logger.Debug("Constraining column spans %v", f.GetColumnSpan())
		ConstrainColumnSpans(limited, f)
	}
}

func ConstrainColumnSpans(limited map[string]int, field HasColumnSpan) {
	// Ensure the limited map has all breakpoints
	fullLimited := AssertColumnSpanFull(limited)

	// If the provided columns are empty, just use max spans (the limit)
	if field.GetColumnSpan() == nil || len(field.GetColumnSpan()) == 0 {
		field.SetColumnSpan(fullLimited)
		return
	}

	// Ensure the field's column span has all breakpoints
	fullSpan := AssertColumnSpanFull(field.GetColumnSpan())

	// Then constrain each breakpoint using the FULL limited map
	constrained := make(map[string]int)
	for _, bp := range breakpoints {
		val := fullSpan[bp]
		maxVal := fullLimited[bp]

		if val > maxVal {
			constrained[bp] = maxVal
		} else if val < 1 {
			constrained[bp] = 1
		} else {
			constrained[bp] = val
		}
	}

	// Set the complete constrained map all at once
	field.SetColumnSpan(constrained)
}
