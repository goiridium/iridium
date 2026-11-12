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

type wideIDModel struct {
	ID    uint
	Name  string
	Notes [32]string
}

type valueGetIDModel struct{ Code string }

func (m valueGetIDModel) GetID() string { return m.Code }

// GetID is read for every table row. It boxed the model to ask whether the
// struct itself had a GetID method, which copied the whole struct to the heap
// on each call; a struct's pointer already has every method the struct has.
func TestGetIDDoesNotCopyTheModel(t *testing.T) {
	model := &wideIDModel{ID: 1234567}
	var got string
	allocs := testing.AllocsPerRun(200, func() { got = GetID(model) })
	if got != "1234567" {
		t.Fatalf("GetID = %q, want 1234567", got)
	}
	// One allocation: the ID's text.
	if allocs > 1 {
		t.Fatalf("GetID allocated %.0f times per call, want at most 1", allocs)
	}
}

func TestGetIDStillAsksAModelBehindAPointerOrInterface(t *testing.T) {
	byValue := &valueGetIDModel{Code: "v"}
	if got := GetID(byValue); got != "v" {
		t.Fatalf("GetID of a value-receiver model = %q, want v", got)
	}
	if got := GetID(&byValue); got != "v" {
		t.Fatalf("GetID through a pointer to a pointer = %q, want v", got)
	}
	var boxed any = valueGetIDModel{Code: "b"}
	if got := GetID(&boxed); got != "b" {
		t.Fatalf("GetID through a pointer to an interface = %q, want b", got)
	}
}

func BenchmarkGetID(b *testing.B) {
	model := &wideIDModel{ID: 1234567}
	b.ReportAllocs()
	for b.Loop() {
		GetID(model)
	}
}
