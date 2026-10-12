package repeater_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
)

type relationshipProduct struct{ Name string }

type relationshipLine struct {
	Note    string
	Product relationshipProduct
}

type relationshipStop struct{ City string }

type relationshipCar struct {
	ID    uint
	Name  string
	Make  struct{ Name string }
	Lines []relationshipLine
	Route struct{ Stops []relationshipStop }
}

// An edit form loads the relationships its fields read. A repeater added
// none for itself, so with the GORM driver a has-many repeater's rows were
// never preloaded and the edit form showed none; a dotted field inside it
// asked for a relationship of the root model ("Product") instead of one of
// its rows ("Lines.Product").
func TestRepeaterRegistersTheRelationshipItsRowsComeFrom(t *testing.T) {
	type M = relationshipCar
	definition := form.NewForm[M](nil).Schema(
		components.NewInputResolvable[M, string]("Name"),
		components.NewInputResolvable[M, string]("Make.Name"),
		layout.NewCardResolvable[M]("Lines").Schema(
			repeater.NewRepeaterResolvable[M]("Lines").Schema(
				components.NewInputResolvable[M, string]("Note"),
				components.NewInputResolvable[M, string]("Product.Name"),
				// The old workaround names the repeater's relationship on a field.
				components.NewInputResolvable[M, string]("Note").Relationship(field.Relationship{Name: "Lines"}),
			),
		),
	)

	got := slices.Sorted(maps.Keys(definition.FieldRelationships))
	want := []string{"Lines", "Lines.Product", "Make"}
	if !slices.Equal(got, want) {
		t.Fatalf("form relationships = %v, want %v", got, want)
	}
}

// Relationship names the relationship a repeater's rows come from when it
// isn't the repeater's own name.
func TestRepeaterRelationshipNamesItsRows(t *testing.T) {
	type M = relationshipCar
	definition := form.NewForm[M](nil).Schema(
		repeater.NewRepeaterResolvable[M]("Stops").
			Relationship(field.Relationship{Name: "Route.Stops"}).
			Schema(components.NewInputResolvable[M, string]("City")),
	)

	got := slices.Sorted(maps.Keys(definition.FieldRelationships))
	if want := []string{"Route.Stops"}; !slices.Equal(got, want) {
		t.Fatalf("form relationships = %v, want %v", got, want)
	}
}
