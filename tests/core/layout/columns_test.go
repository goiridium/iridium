package layout

import (
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/core/layout"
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
	result := layout.ColumnSpanFixed(3)
	expected := map[string]int{
		"xs":  3,
		"sm":  3,
		"md":  3,
		"lg":  3,
		"xl":  3,
		"2xl": 3,
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("layout.ColumnSpanFixed(3) = %v, want %v", result, expected)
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
				"xs":  layout.DefaultSpan,
				"sm":  layout.DefaultSpan,
				"md":  layout.DefaultSpan,
				"lg":  layout.DefaultSpan,
				"xl":  layout.DefaultSpan,
				"2xl": layout.DefaultSpan,
			},
		},
		{
			name:  "only larger breakpoints specified",
			input: map[string]int{"lg": 8, "2xl": 12},
			expected: map[string]int{
				"xs":  layout.DefaultSpan,
				"sm":  layout.DefaultSpan,
				"md":  layout.DefaultSpan,
				"lg":  8,
				"xl":  8,
				"2xl": 12,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := layout.AssertColumnSpanFull(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("layout.AssertColumnSpanFull(%v) = %v, want %v", tt.input, result, tt.expected)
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
			limited: layout.ColumnSpanFixed(12),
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
			limited: layout.ColumnSpanFixed(12),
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
			layout.ConstrainColumnSpans(tt.limited, mock)
			result := mock.GetColumnSpan()

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("After layout.ConstrainColumnSpans, got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestConstrainColumnSpansArr(t *testing.T) {
	limited := map[string]int{"xs": 6, "lg": 12}

	fields := []layout.HasColumnSpan{
		&mockColumnSpan{columnSpan: map[string]int{"xs": 3}},
		&mockColumnSpan{columnSpan: map[string]int{"xs": 8, "lg": 10}},
		&mockColumnSpan{columnSpan: map[string]int{"lg": 20}},
	}

	layout.ConstrainColumnSpansArr(limited, fields)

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
			"xs":  layout.DefaultSpan,
			"sm":  layout.DefaultSpan,
			"md":  layout.DefaultSpan,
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
