package columns

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components"
)

func TestColumnComponentHTMXAttributesCarryCSPNonce(t *testing.T) {
	previousConfig := config.Config
	config.Config = &config.IridiumConfig{CSPMode: true}
	t.Cleanup(func() { config.Config = previousConfig })

	componentAttributes := templ.Attributes{"hx-get": "/cell/details"}
	cell := column.ColumnCellConcrete[struct{}]{ComponentAttributeMap: componentAttributes}
	ctx := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	tests := map[string]templ.Component{
		"text": NewTextColumn(components.TextColumnInstance[struct{}]{
			ColumnInstance: column.ColumnInstance[struct{}]{ColumnCellConcrete: cell, ValueStr: "value"},
		}).Component(),
		"icon": NewIconColumn(components.IconColumnInstance[struct{}]{
			ColumnInstance:         column.ColumnInstance[struct{}]{ColumnCellConcrete: cell},
			IconColumnCellConcrete: components.IconColumnCellConcrete{IconObj: icons.Circle},
		}).Component(),
	}

	for name, component := range tests {
		t.Run(name, func(t *testing.T) {
			var rendered bytes.Buffer
			if err := component.Render(ctx, &rendered); err != nil {
				t.Fatalf("render %s column: %v", name, err)
			}
			markup := rendered.String()
			if !strings.Contains(markup, `hx-get="/cell/details"`) || !strings.Contains(markup, `hx-nonce="request-nonce"`) {
				t.Fatalf("expected component HTMX attributes to carry the request nonce, got %s", markup)
			}
		})
	}
}

// An icon column's ComponentAttributes replaced the icon's own attributes,
// so a class set on the icon (its size, colour) was lost. They are merged
// over the icon's, and a class is added to the icon's own.
func TestIconColumnAttributesKeepTheIconsClass(t *testing.T) {
	cell := column.ColumnCellConcrete[struct{}]{ComponentAttributeMap: templ.Attributes{"class": "text-red-500", "data-probe": "1"}}
	instance := components.IconColumnInstance[struct{}]{
		ColumnInstance:         column.ColumnInstance[struct{}]{ColumnCellConcrete: cell},
		IconColumnCellConcrete: components.IconColumnCellConcrete{IconObj: icons.Circle.Class("size-6")},
	}
	var rendered bytes.Buffer
	if err := NewIconColumn(instance).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatal(err)
	}
	markup := rendered.String()
	for _, want := range []string{"size-6", "text-red-500", `data-probe="1"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("the icon lost %q: %s", want, markup)
		}
	}
	if got := icons.Circle.AttributesMap["data-probe"]; got != nil {
		t.Errorf("the shared icon was changed: data-probe=%v", got)
	}
}
