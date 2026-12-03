package fieldutil

import (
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
