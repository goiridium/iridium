package core

import (
	"testing"

	"github.com/google/uuid"
)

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

type uuidIDModel struct {
	ID   uuid.UUID
	Name string
}

// A model keyed by a UUID (an array type) had an ID SetID could not write
// ("unsupported ID field type: array"). SetID now parses a key type from its
// text form, and CopyID copies any ID as it is.
func TestArrayIDs(t *testing.T) {
	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	model := &uuidIDModel{}
	if err := SetID(model, id.String()); err != nil || model.ID != id {
		t.Fatalf("SetID: %v, ID %s", err, model.ID)
	}
	if err := SetID(model, "not-a-uuid"); err == nil {
		t.Fatal("SetID accepted text that is not a UUID")
	}
	copied := &uuidIDModel{Name: "copy"}
	if !CopyID(copied, &uuidIDModel{ID: id}) || copied.ID != id || copied.Name != "copy" {
		t.Fatalf("CopyID gave %+v", copied)
	}
}
