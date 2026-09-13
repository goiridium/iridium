package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
)

type formDefinitionCopyModel struct{}

func TestSchemaReplacesDerivedRelationships(t *testing.T) {
	first := components.NewInputResolvable[formDefinitionCopyModel, string]("First").
		Relationship(field.Relationship{Name: "FirstRelationship"})
	second := components.NewInputResolvable[formDefinitionCopyModel, string]("Second").
		Relationship(field.Relationship{Name: "SecondRelationship"})

	definition := form.NewForm[formDefinitionCopyModel](nil).Schema(first)
	definition.Schema(second)

	if _, ok := definition.FieldRelationships["FirstRelationship"]; ok {
		t.Fatal("replacing the schema retained a relationship from the old schema")
	}
	if _, ok := definition.FieldRelationships["SecondRelationship"]; !ok {
		t.Fatal("replacing the schema did not register the new relationship")
	}
}

func TestFormDefinitionCopyOwnsComponentState(t *testing.T) {
	definition := form.NewForm[formDefinitionCopyModel](nil).
		FEID("original").
		Schema(components.NewInputResolvable[formDefinitionCopyModel, string]("Name"))
	definition.FieldRelationships["Original"] = nil

	copied := definition.Copy().FEID("copy")
	copied.FieldRelationships["Copy"] = nil

	if definition.GetFEID() != "original" {
		t.Fatalf("copying and changing FEID changed the source to %q", definition.GetFEID())
	}
	if _, ok := definition.FieldRelationships["Copy"]; ok {
		t.Fatal("copying a form shared its relationship map with the source")
	}
}

func TestNewFormResolvableDoesNotMutateTheDefinitionItReceives(t *testing.T) {
	definition := form.NewForm[formDefinitionCopyModel](nil)
	initialMutations := len(definition.FieldArrResolutionMutations)

	first := form.NewFormResolvable("first", definition)
	second := form.NewFormResolvable("second", definition)

	if got := len(definition.FieldArrResolutionMutations); got != initialMutations {
		t.Fatalf("creating a form route mutated the source definition with %d mutations", got-initialMutations)
	}
	if got := len(first.FormDefinition.FieldArrResolutionMutations); got != initialMutations+1 {
		t.Fatalf("first form route has %d mutations, want %d", got, initialMutations+1)
	}
	if got := len(second.FormDefinition.FieldArrResolutionMutations); got != initialMutations+1 {
		t.Fatalf("second form route has %d mutations, want %d", got, initialMutations+1)
	}
}
