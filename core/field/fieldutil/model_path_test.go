package fieldutil

import (
	"database/sql"
	"reflect"
	"testing"
)

type modelPathAudit struct{ By string }

type modelPathLine struct {
	Count *int
	Notes []string
}

type modelPathOrder struct {
	modelPathAudit
	Total    float64
	Seats    uint8
	Renamed  int `form:"seat_count"`
	Skipped  int `form:"-"`
	Lines    []modelPathLine
	Matrix   [2][]int
	Customer *struct{ Age int }
}

func TestModelValueFollowsFormDataPaths(t *testing.T) {
	three := 3
	model := &modelPathOrder{
		modelPathAudit: modelPathAudit{By: "Ada"},
		Renamed:        12,
		Lines:          []modelPathLine{{}, {Count: &three, Notes: []string{"a", "b"}}},
		Matrix:         [2][]int{nil, {7, 8}},
	}
	for path, want := range map[string]any{
		"By":             "Ada",
		"seat_count":     12,
		"Lines[1].Count": &three,
		"Lines[1].Notes": []string{"a", "b"},
		"Matrix[1][0]":   7,
	} {
		got, ok := ModelValue(model, path)
		if !ok || !reflect.DeepEqual(got.Interface(), want) {
			t.Errorf("%s: got %v (%v), want %v", path, got, ok, want)
		}
	}
	for _, path := range []string{"Renamed", "Skipped", "Missing", "Total[0]", "Lines.Count", "Lines[2].Count", "Lines[-1].Count", "Lines[x].Count", "Matrix[0][0]", "Customer.Age"} {
		if got, ok := ModelValue(model, path); ok {
			t.Errorf("%s resolved to %v; want no value", path, got)
		}
	}
	if _, ok := ModelValue(nil, "Total"); ok {
		t.Error("a missing model has no values")
	}
}

// A form field's name isn't always the Go name of the model field it saves into.
func TestModelFieldIsTheOneAFormFieldSavesInto(t *testing.T) {
	for name, want := range map[string]string{
		"Total": "Total", "seat_count": "Renamed", "By": "By",
		"Renamed": "", "Skipped": "", "Missing": "", "Customer.Age": "", "Lines[0]": "",
	} {
		if got, ok := ModelField(reflect.TypeFor[*modelPathOrder](), name); got.Name != want || ok != (want != "") {
			t.Errorf("%s: got %q (%v), want %q", name, got.Name, ok, want)
		}
	}
}

func TestModelFieldTypeFollowsFormDataPaths(t *testing.T) {
	model := reflect.TypeFor[modelPathOrder]()
	for path, want := range map[string]reflect.Type{
		"Total":          reflect.TypeFor[float64](),
		"Seats":          reflect.TypeFor[uint8](),
		"seat_count":     reflect.TypeFor[int](),
		"By":             reflect.TypeFor[string](),
		"Lines[0].Count": reflect.TypeFor[*int](),
		"Lines[3].Notes": reflect.TypeFor[[]string](),
		"Matrix[1][0]":   reflect.TypeFor[int](),
		"Customer.Age":   reflect.TypeFor[int](),
	} {
		got, ok := ModelFieldType(model, path)
		if !ok || got != want {
			t.Errorf("%s: got %v (%v), want %v", path, got, ok, want)
		}
	}
	for _, path := range []string{"Renamed", "Skipped", "Missing", "Total[0]", "Lines.Count"} {
		if got, ok := ModelFieldType(model, path); ok {
			t.Errorf("%s resolved to %v; want no field", path, got)
		}
	}
}

func TestHoldsBoolFollowsFormDataPaths(t *testing.T) {
	type flag bool
	type row struct{ Done sql.Null[bool] }
	type task struct {
		Paid     bool
		Reviewed *bool
		Archived sql.NullBool
		Starred  flag
		Answers  []bool
		Rows     []row
		Note     string
		Count    int
		DueAt    sql.NullTime
	}
	model := reflect.TypeFor[task]()
	for path, want := range map[string]bool{
		"Paid": true, "Reviewed": true, "Archived": true, "Starred": true, "Answers": true, "Rows[2].Done": true,
		"Note": false, "Count": false, "DueAt": false, "Rows": false, "Missing": false,
	} {
		if got := HoldsBool(model, path); got != want {
			t.Errorf("HoldsBool(%s) = %t, want %t", path, got, want)
		}
	}
}
