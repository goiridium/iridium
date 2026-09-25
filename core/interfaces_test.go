package core

import "testing"

func TestGetIDFieldNameReturnsEmptyForNonStructModel(t *testing.T) {
	if got := GetIDFieldName[any](); got != "" {
		t.Fatalf("ID field name for interface model = %q, want empty", got)
	}
}

type embeddedIDBase struct {
	ID uint
}

type embeddedIDModel struct {
	*embeddedIDBase
	Name string
}

// A model can take its ID from an embedded pointer (type M struct{ *Base }).
// GetID and SetID walked into the nil embedded pointer with FieldByIndex and
// panicked; GetID is called for every table row, so one such row broke the
// whole table.
func TestIDThroughNilEmbeddedPointer(t *testing.T) {
	model := &embeddedIDModel{Name: "unsaved"}
	if got := GetID(model); got != "" {
		t.Fatalf("GetID with a nil embedded base = %q, want empty", got)
	}
	if err := SetID(model, "7"); err == nil {
		t.Fatal("SetID through a nil embedded base should report an error")
	}

	model.embeddedIDBase = &embeddedIDBase{}
	if err := SetID(model, "7"); err != nil {
		t.Fatalf("SetID: %v", err)
	}
	if got := GetID(model); got != "7" {
		t.Fatalf("GetID = %q, want 7", got)
	}
}
