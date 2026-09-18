package core

import "testing"

func TestGetIDFieldNameReturnsEmptyForNonStructModel(t *testing.T) {
	if got := GetIDFieldName[any](); got != "" {
		t.Fatalf("ID field name for interface model = %q, want empty", got)
	}
}
