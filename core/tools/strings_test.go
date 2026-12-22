package tools_test

import (
	"reflect"
	"testing"

	"github.com/goiridium/iridium/core/tools"
)

func TestFastToString(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		value any
		want  string
	}{
		{"string", "hello", "hello"},
		{"empty string", "", ""},
		{"int", 42, "42"},
		{"int8", int8(-5), "-5"},
		{"int16", int16(1000), "1000"},
		{"int32", int32(0), "0"},
		{"int64", int64(9999999999), "9999999999"},
		{"uint", uint(7), "7"},
		{"uint8", uint8(255), "255"},
		{"uint16", uint16(65535), "65535"},
		{"uint32", uint32(0), "0"},
		{"uint64", uint64(1), "1"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"float32", float32(1.5), "1.5"},
		{"float64", float64(2.718), "2.718"},
		{"negative int", -100, "-100"},
		{"zero int", 0, "0"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := tools.FastToString(reflect.ValueOf(tc.value))
			if got != tc.want {
				t.Errorf("FastToString(%v): got %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

func TestFastToString_DefaultCase(t *testing.T) {
	t.Parallel()
	// A struct falls through to fmt.Sprintf - just ensure it doesn't panic
	type myStruct struct{ Name string }
	v := reflect.ValueOf(myStruct{Name: "test"})
	result := tools.FastToString(v)
	if result == "" {
		t.Error("expected non-empty result for struct default case")
	}
}

func TestFastToString_UnreadableValuesAreEmptyInsteadOfPanicking(t *testing.T) {
	t.Parallel()
	type inner struct{ A string }
	type outer struct{ hidden inner }

	if got := tools.FastToString(reflect.Value{}); got != "" {
		t.Errorf("invalid value: got %q, want empty", got)
	}
	unexported := reflect.ValueOf(outer{hidden: inner{A: "secret"}}).Field(0)
	if got := tools.FastToString(unexported); got != "" {
		t.Errorf("unexported struct field: got %q, want empty", got)
	}
}

// fmt follows a map that holds itself until the stack is full, which ends the
// process.
func TestFastToString_AValueThatHoldsItselfIsEmpty(t *testing.T) {
	type menu map[string]menu
	top := menu{}
	top["File"] = menu{"Recent": top}
	if got := tools.FastToString(reflect.ValueOf(top)); got != "" {
		t.Errorf("a menu that holds itself is %q, want nothing", got)
	}
}
