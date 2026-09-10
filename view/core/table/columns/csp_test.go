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
		"text": NewConcreteTextColumn(components.TextColumnInstance[struct{}]{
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
