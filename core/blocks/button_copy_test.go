package blocks

import (
	"reflect"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/blocks/config"
)

// ButtonConcrete.Copy listed its fields by hand and left out IsHTMLLinkBool,
// so a copied link button rendered as a <button>. Every field must survive a
// copy; set a new field below and Copy is checked for it too.
func TestButtonConcreteCopyKeepsEveryField(t *testing.T) {
	original := &ButtonConcrete{
		NameStr:                    "export",
		LabelStr:                   "Export",
		TooltipStr:                 "Export the records",
		StyleStr:                   config.ButtonStyleOutline,
		SizeStr:                    config.ButtonSizeLarge,
		DisabledBool:               true,
		HiddenBool:                 true,
		IconObj:                    &icon.Icon{},
		ShortcutObj:                shortcuts.NewShortcut("Ctrl+E"),
		HideShortcutBool:           true,
		RequiresConfirmationBool:   true,
		ConfirmationMessageStr:     "Export everything?",
		ConfirmationTitleStr:       "Export",
		ConfirmationButtonLabelStr: "Export it",
		IsHTMLLinkBool:             true,
		AttributesMap:              templ.Attributes{"href": "/export"},
	}
	fields := reflect.ValueOf(original).Elem()
	for i := range fields.NumField() {
		if fields.Field(i).IsZero() {
			t.Fatalf("give %s a value in this test so that Copy is checked for it", fields.Type().Field(i).Name)
		}
	}

	copied := original.Copy()
	if !reflect.DeepEqual(original, copied) {
		t.Fatalf("copy %+v differs from the original %+v", *copied, *original)
	}
	copied.AttributesMap["href"] = "/elsewhere"
	if original.AttributesMap["href"] != "/export" {
		t.Fatal("the copy shares the original's attribute map")
	}
}
