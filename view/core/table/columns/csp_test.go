package columns

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/internal/apptest"
)

func TestColumnComponentHTMXAttributesCarryCSPNonce(t *testing.T) {
	previousConfig := apptest.Config()
	apptest.SetConfig(&config.IridiumConfig{CSPMode: true})
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })

	componentAttributes := templ.Attributes{"hx-get": "/cell/details"}
	cell := column.Cell{ComponentAttributeMap: componentAttributes}
	ctx := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	tests := map[string]templ.Component{
		"text": NewTextColumn(&columns.TextCell{
			Cell: column.Cell{ComponentAttributeMap: cell.ComponentAttributeMap, ValueStr: "value"},
		}).Component(),
		"icon": NewIconColumn(&columns.IconCell{
			Cell:                   column.Cell{ComponentAttributeMap: cell.ComponentAttributeMap},
			IconColumnCellConcrete: columns.IconColumnCellConcrete{IconObj: icons.Circle},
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
	instance := &columns.IconCell{
		Cell:                   column.Cell{ComponentAttributeMap: templ.Attributes{"class": "tone-probe", "data-probe": "1"}},
		IconColumnCellConcrete: columns.IconColumnCellConcrete{IconObj: icons.Circle.Class("icon-probe")},
	}
	var rendered bytes.Buffer
	if err := NewIconColumn(instance).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatal(err)
	}
	markup := rendered.String()
	for _, want := range []string{"icon-probe", "tone-probe", `data-probe="1"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("the icon lost %q: %s", want, markup)
		}
	}
	if got := icons.Circle.AttributesMap["data-probe"]; got != nil {
		t.Errorf("the shared icon was changed: data-probe=%v", got)
	}
}

// An image or custom column rendered its own class, then the class given in
// ComponentAttributes as a second class attribute, which the browser ignores:
// an image couldn't be resized with a class in ComponentAttributes. The
// classes are merged into one attribute.
func TestColumnComponentClassesAreMerged(t *testing.T) {
	cell := column.Cell{ValueStr: "/ada.png", ComponentAttributeMap: templ.Attributes{"class": "thumb-large", "data-probe": "1"}}
	for name, tc := range map[string]struct {
		component templ.Component
		want      string
	}{
		"image":  {NewImageColumn(&columns.ImageCell{Cell: cell}).Component(), `class="ir-image-column thumb-large"`},
		"custom": {NewCustomColumn(&columns.CustomCell{Cell: cell}).Component(), `class="ir-table-cell-content thumb-large"`},
	} {
		var rendered bytes.Buffer
		if err := tc.component.Render(context.Background(), &rendered); err != nil {
			t.Fatalf("render %s column: %v", name, err)
		}
		markup := rendered.String()
		if !strings.Contains(markup, tc.want) || strings.Count(markup, "class=") != 1 || !strings.Contains(markup, `data-probe="1"`) {
			t.Errorf("%s column: want one %s and the other attributes, got %s", name, tc.want, markup)
		}
	}
}
