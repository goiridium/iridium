package table

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func TestInfiniteRowAttributesAreConfiguredSeparatelyFromTableAttributes(t *testing.T) {
	definition := &TableDefinition[struct{}]{}
	definition.
		Attributes(templ.Attributes{"data-table-only": "true"}).
		InfiniteRowAttributes(templ.Attributes{"hx-include": "#csv-import-form"})

	ctx := &ctxDriver.Column{}
	if _, exists := definition.AttributesMap.Get(ctx)["hx-include"]; exists {
		t.Fatal("table root attributes should not inherit infinite row attributes")
	}
	if got := definition.InfiniteRowAttributesMap.Get(ctx)["hx-include"]; got != "#csv-import-form" {
		t.Fatalf("expected explicit infinite row hx-include, got %v", got)
	}
}
