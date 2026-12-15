package fieldutil

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/logger"
)

type HasColumnSpan interface {
	GetColumnSpan() map[string]int
	SetColumnSpan(columnSpan map[string]int)
}

const DefaultSpan = 1

var breakpoints = []string{"xs", "sm", "md", "lg", "xl", "2xl"}

// ColumnSpanFullWhen is the column span of ColumnSpanFullFn: the whole grid
// (an empty map, which the grid resolves to its own column count) when full
// returns true, and the default single column (nil) otherwise. An error full
// returns is the span's.
func ColumnSpanFullWhen[C any](full func(ctx C) (bool, error)) func(ctx C) (map[string]int, error) {
	return func(ctx C) (map[string]int, error) {
		isFull, err := full(ctx)
		if err != nil {
			return nil, err
		}
		if isFull {
			return map[string]int{}, nil
		}
		return nil, nil
	}
}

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

	// If the provided columns are nil (unset), just use 1 to have each element span a single entry
	if field.GetColumnSpan() == nil {
		field.SetColumnSpan(ColumnSpanFixed(1))
		return
	} else if len(field.GetColumnSpan()) == 0 {
		// If the provided columns are initalized but empty, then set to max (used for ColumnSpanFull)
		field.SetColumnSpan(fullLimited)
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

func BuildColumnSpanAttrs(spans map[string]int) string {
	classParts := make([]string, 0, 6)

	// Ensure we have all breakpoints filled in
	fullSpans := AssertColumnSpanFull(spans)

	// Always add the base (xs) span
	lastVal := fullSpans["xs"]
	classParts = append(classParts, "col-span-"+strconv.Itoa(lastVal))

	for _, bp := range breakpoints {
		val := fullSpans[bp]
		if val != lastVal {
			classParts = append(classParts, fmt.Sprintf("%s:col-span-%d", bp, val))
			lastVal = val
		}
	}

	return strings.Join(classParts, " ")
}

func BuildGridColsClass(cols map[string]int) string {
	classParts := make([]string, 0, 6)

	if len(cols) == 0 {
		return fmt.Sprintf("grid-cols-%d", DefaultSpan)
	}

	// Ensure we have all breakpoints filled in
	fullCols := AssertColumnSpanFull(cols)

	// Always add the base (xs) columns
	lastVal := fullCols["xs"]
	classParts = append(classParts, "grid-cols-"+strconv.Itoa(lastVal))

	// Only add responsive variants when the value changes
	for _, bp := range breakpoints {
		val := fullCols[bp]
		if val != lastVal {
			classParts = append(classParts, fmt.Sprintf("%s:grid-cols-%d", bp, val))
			lastVal = val
		}
	}

	return strings.Join(classParts, " ")
}
