package fieldUtil_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/core/field/fieldUtil"
)

// Mock implementation for testing
type mockColumnSpan struct {
	columnSpan map[string]int
}

func (m *mockColumnSpan) GetColumnSpan() map[string]int {
	return m.columnSpan
}

func (m *mockColumnSpan) SetColumnSpan(columnSpan map[string]int) {
	m.columnSpan = columnSpan
}

func TestColumnSpanFixed(t *testing.T) {
	result := fieldUtil.ColumnSpanFixed(3)
	expected := map[string]int{
		"xs":  3,
		"sm":  3,
		"md":  3,
		"lg":  3,
		"xl":  3,
		"2xl": 3,
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("ColumnSpanFixed(3) = %v, want %v", result, expected)
	}
}

func TestBuildColumnSpanAttrs(t *testing.T) {
	tests := []struct {
		name     string
		spans    map[string]int
		expected string
	}{
		{
			name:     "all same value",
			spans:    map[string]int{"xs": 4},
			expected: "col-span-4",
		},
		{
			name:     "all same value explicit",
			spans:    map[string]int{"xs": 4, "sm": 4, "md": 4, "lg": 4, "xl": 4, "2xl": 4},
			expected: "col-span-4",
		},
		{
			name:     "change at md",
			spans:    map[string]int{"xs": 2, "md": 4},
			expected: "col-span-2 md:col-span-4",
		},
		{
			name:     "multiple changes",
			spans:    map[string]int{"xs": 1, "sm": 2, "md": 4, "lg": 6},
			expected: "col-span-1 sm:col-span-2 md:col-span-4 lg:col-span-6",
		},
		{
			name:     "change then back",
			spans:    map[string]int{"xs": 2, "md": 6, "xl": 2},
			expected: "col-span-2 md:col-span-6 xl:col-span-2",
		},
		{
			name:     "only large breakpoints",
			spans:    map[string]int{"lg": 8, "2xl": 12},
			expected: fmt.Sprintf("col-span-%d lg:col-span-8 2xl:col-span-12", fieldUtil.DefaultSpan),
		},
		{
			name:     "skip unchanged middle breakpoints",
			spans:    map[string]int{"xs": 3, "sm": 3, "md": 3, "lg": 6, "xl": 6, "2xl": 6},
			expected: "col-span-3 lg:col-span-6",
		},
		{
			name:     "empty map uses default",
			spans:    map[string]int{},
			expected: fmt.Sprintf("col-span-%d", fieldUtil.DefaultSpan),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fieldUtil.BuildColumnSpanAttrs(tt.spans)
			if result != tt.expected {
				t.Errorf("BuildColumnSpanAttrs(%v) = %q, want %q", tt.spans, result, tt.expected)
			}
		})
	}
}

func TestAssertColumnSpanFull(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]int
		expected map[string]int
	}{
		{
			name:  "only xs specified",
			input: map[string]int{"xs": 2},
			expected: map[string]int{
				"xs":  2,
				"sm":  2,
				"md":  2,
				"lg":  2,
				"xl":  2,
				"2xl": 2,
			},
		},
		{
			name:  "xs and md specified",
			input: map[string]int{"xs": 2, "md": 4},
			expected: map[string]int{
				"xs":  2,
				"sm":  2,
				"md":  4,
				"lg":  4,
				"xl":  4,
				"2xl": 4,
			},
		},
		{
			name:  "all breakpoints specified",
			input: map[string]int{"xs": 1, "sm": 2, "md": 3, "lg": 4, "xl": 5, "2xl": 6},
			expected: map[string]int{
				"xs":  1,
				"sm":  2,
				"md":  3,
				"lg":  4,
				"xl":  5,
				"2xl": 6,
			},
		},
		{
			name:  "empty map uses default",
			input: map[string]int{},
			expected: map[string]int{
				"xs":  fieldUtil.DefaultSpan,
				"sm":  fieldUtil.DefaultSpan,
				"md":  fieldUtil.DefaultSpan,
				"lg":  fieldUtil.DefaultSpan,
				"xl":  fieldUtil.DefaultSpan,
				"2xl": fieldUtil.DefaultSpan,
			},
		},
		{
			name:  "only larger breakpoints specified",
			input: map[string]int{"lg": 8, "2xl": 12},
			expected: map[string]int{
				"xs":  fieldUtil.DefaultSpan,
				"sm":  fieldUtil.DefaultSpan,
				"md":  fieldUtil.DefaultSpan,
				"lg":  8,
				"xl":  8,
				"2xl": 12,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fieldUtil.AssertColumnSpanFull(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("AssertColumnSpanFull(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestConstrainColumnSpans(t *testing.T) {
	tests := []struct {
		name     string
		limited  map[string]int
		initial  map[string]int
		expected map[string]int
	}{
		{
			name:    "constrain exceeding values",
			limited: map[string]int{"xs": 6},
			initial: map[string]int{"xs": 12},
			expected: map[string]int{
				"xs":  6,
				"sm":  6,
				"md":  6,
				"lg":  6,
				"xl":  6,
				"2xl": 6,
			},
		},
		{
			name:    "allow values within limit",
			limited: map[string]int{"xs": 6},
			initial: map[string]int{"xs": 3},
			expected: map[string]int{
				"xs":  3,
				"sm":  3,
				"md":  3,
				"lg":  3,
				"xl":  3,
				"2xl": 3,
			},
		},
		{
			name:    "constrain with different breakpoints",
			limited: map[string]int{"xs": 6, "md": 12},
			initial: map[string]int{"xs": 4, "md": 16},
			expected: map[string]int{
				"xs":  4,
				"sm":  4,
				"md":  12,
				"lg":  12,
				"xl":  12,
				"2xl": 12,
			},
		},
		{
			name:    "handle zero or negative values",
			limited: map[string]int{"xs": 6},
			initial: map[string]int{"xs": 0, "md": -2},
			expected: map[string]int{
				"xs":  1,
				"sm":  1,
				"md":  1,
				"lg":  1,
				"xl":  1,
				"2xl": 1,
			},
		},
		{
			name:    "matching keys work correctly",
			limited: fieldUtil.ColumnSpanFixed(12),
			initial: map[string]int{"xs": 2, "lg": 6},
			expected: map[string]int{
				"xs":  2,
				"sm":  2,
				"md":  2,
				"lg":  6,
				"xl":  6,
				"2xl": 6,
			},
		},
		{
			name:    "empty inital map just becomes the limited map",
			limited: fieldUtil.ColumnSpanFixed(12),
			initial: map[string]int{},
			expected: map[string]int{
				"xs":  12,
				"sm":  12,
				"md":  12,
				"lg":  12,
				"xl":  12,
				"2xl": 12,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockColumnSpan{columnSpan: tt.initial}
			fieldUtil.ConstrainColumnSpans(tt.limited, mock)
			result := mock.GetColumnSpan()

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("After ConstrainColumnSpans, got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestConstrainColumnSpansArr(t *testing.T) {
	limited := map[string]int{"xs": 6, "lg": 12}

	fields := []fieldUtil.HasColumnSpan{
		&mockColumnSpan{columnSpan: map[string]int{"xs": 3}},
		&mockColumnSpan{columnSpan: map[string]int{"xs": 8, "lg": 10}},
		&mockColumnSpan{columnSpan: map[string]int{"lg": 20}},
	}

	fieldUtil.ConstrainColumnSpansArr(limited, fields)

	expected := []map[string]int{
		{
			"xs":  3,
			"sm":  3,
			"md":  3,
			"lg":  3,
			"xl":  3,
			"2xl": 3,
		},
		{
			"xs":  6,
			"sm":  6,
			"md":  6,
			"lg":  10,
			"xl":  10,
			"2xl": 10,
		},
		{
			"xs":  fieldUtil.DefaultSpan,
			"sm":  fieldUtil.DefaultSpan,
			"md":  fieldUtil.DefaultSpan,
			"lg":  12,
			"xl":  12,
			"2xl": 12,
		},
	}

	for i, field := range fields {
		result := field.GetColumnSpan()
		if !reflect.DeepEqual(result, expected[i]) {
			t.Errorf("Field %d: got %v, want %v", i, result, expected[i])
		}
	}
}

func TestBuildGridColsClass(t *testing.T) {
	tests := []struct {
		name     string
		cols     map[string]int
		expected string
	}{
		{
			name:     "empty map",
			cols:     map[string]int{},
			expected: fmt.Sprintf("grid-cols-%d", fieldUtil.DefaultSpan),
		},
		{
			name:     "all same value",
			cols:     map[string]int{"xs": 3},
			expected: "grid-cols-3",
		},
		{
			name:     "all same value explicit",
			cols:     map[string]int{"xs": 6, "sm": 6, "md": 6, "lg": 6, "xl": 6, "2xl": 6},
			expected: "grid-cols-6",
		},
		{
			name:     "change at md",
			cols:     map[string]int{"xs": 1, "md": 2},
			expected: "grid-cols-1 md:grid-cols-2",
		},
		{
			name:     "multiple changes",
			cols:     map[string]int{"xs": 1, "sm": 2, "md": 3, "lg": 4},
			expected: "grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4",
		},
		{
			name:     "mobile and desktop different",
			cols:     map[string]int{"xs": 1, "lg": 3},
			expected: "grid-cols-1 lg:grid-cols-3",
		},
		{
			name:     "skip unchanged middle breakpoints",
			cols:     map[string]int{"xs": 2, "sm": 2, "md": 2, "lg": 4, "xl": 4, "2xl": 4},
			expected: "grid-cols-2 lg:grid-cols-4",
		},
		{
			name:     "change then back",
			cols:     map[string]int{"xs": 2, "md": 4, "xl": 2},
			expected: "grid-cols-2 md:grid-cols-4 xl:grid-cols-2",
		},
		{
			name:     "only large breakpoints specified",
			cols:     map[string]int{"lg": 6, "2xl": 12},
			expected: "grid-cols-1 lg:grid-cols-6 2xl:grid-cols-12",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fieldUtil.BuildGridColsClass(tt.cols)
			if result != tt.expected {
				t.Errorf("BuildGridColsClass(%v) = %q, want %q", tt.cols, result, tt.expected)
			}
		})
	}
}
