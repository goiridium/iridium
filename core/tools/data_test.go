package tools_test

import (
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/core/tools"
)

func TestMergeMaps(t *testing.T) {
	type args[K comparable, V any] struct {
		a map[K]V
		b map[K]V
	}

	type testCase[K comparable, V any] struct {
		name string
		args args[K, V] // Fixed: This was wrongly typed as map[K]V
		want map[K]V
	}

	tests := []testCase[string, int]{
		{
			name: "merges two non-overlapping maps",
			args: args[string, int]{ // Fixed: Use struct literal, not map syntax
				a: map[string]int{"one": 1},
				b: map[string]int{"two": 2},
			},
			want: map[string]int{"one": 1, "two": 2},
		},
		{
			name: "overwrites values from map a with map b",
			args: args[string, int]{
				a: map[string]int{"one": 1, "two": 2},
				b: map[string]int{"one": 11, "three": 3},
			},
			want: map[string]int{"one": 11, "two": 2, "three": 3},
		},
		{
			name: "handles empty map a",
			args: args[string, int]{
				a: map[string]int{},
				b: map[string]int{"one": 1},
			},
			want: map[string]int{"one": 1},
		},
		{
			name: "handles empty map b",
			args: args[string, int]{
				a: map[string]int{"one": 1},
				b: map[string]int{},
			},
			want: map[string]int{"one": 1},
		},
		{
			name: "handles both empty maps",
			args: args[string, int]{
				a: map[string]int{},
				b: map[string]int{},
			},
			want: map[string]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tools.MergeMaps(tt.args.a, tt.args.b); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("MergeMaps() = %v, want %v", got, tt.want)
			}
		})
	}
}
