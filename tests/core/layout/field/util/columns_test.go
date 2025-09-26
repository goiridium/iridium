package util

import (
	"reflect"
	"testing"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core/field/util"
)

func TestBuildColumnSpanAttrs(t *testing.T) {
	// Define the structure for our test cases
	testCases := []struct {
		name          string
		spans         map[string]int
		formColumns   int
		expectedAttrs templ.Attributes
	}{
		{
			name: "Basic case with responsive spans",
			spans: map[string]int{
				"xs": 12,
				"md": 6,
				"lg": 4,
			},
			formColumns: 12,
			expectedAttrs: templ.Attributes{
				"data-col-span":    "12",
				"data-col-span-md": "6",
				"data-col-span-lg": "4",
			},
		},
		{
			name: "Span value exceeds form columns",
			spans: map[string]int{
				"xs": 8,
				"lg": 10, // This should be capped at 8
			},
			formColumns: 8,
			expectedAttrs: templ.Attributes{
				"data-col-span":    "8",
				"data-col-span-lg": "8",
			},
		},
		{
			name: "No xs span provided, should use default",
			spans: map[string]int{
				"sm": 6,
				"xl": 3,
			},
			formColumns: 12,
			expectedAttrs: templ.Attributes{
				"data-col-span":    "1", // DefaultSpan is 1
				"data-col-span-sm": "6",
				"data-col-span-xl": "3",
			},
		},
		{
			name:        "Empty spans map",
			spans:       map[string]int{},
			formColumns: 12,
			expectedAttrs: templ.Attributes{
				"data-col-span": "1", // Should fall back to DefaultSpan
			},
		},
		{
			name: "Zero and negative values should be ignored",
			spans: map[string]int{
				"xs": 2,
				"md": 0,  // Should be ignored
				"lg": -5, // Should be ignored
			},
			formColumns: 4,
			expectedAttrs: templ.Attributes{
				"data-col-span": "2",
			},
		},
	}

	// Iterate over the test cases
	for _, tc := range testCases {
		t.Run(
			tc.name, func(t *testing.T) {
				// Execute the function under test
				gotAttrs := util.BuildColumnSpanAttrs(tc.spans, tc.formColumns)

				// Compare the actual result with the expected result
				if !reflect.DeepEqual(gotAttrs, tc.expectedAttrs) {
					t.Errorf("BuildColumnSpanAttrs() = %v, want %v", gotAttrs, tc.expectedAttrs)
				}
			},
		)
	}
}
