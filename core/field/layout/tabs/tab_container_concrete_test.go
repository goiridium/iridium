package tabs

import (
	"testing"

	"github.com/iridiumgo/iridium/core/field"
)

func testTab(id string, disabled bool) *TabConcrete {
	return &TabConcrete{
		BaseFormFieldLayoutConcrete: &field.BaseFormFieldLayoutConcrete{
			BaseFormFieldConcrete: field.BaseFormFieldConcrete{
				BaseFieldConcrete: &field.BaseFieldConcrete{
					IDStr:        id,
					DisabledBool: disabled,
				},
			},
		},
	}
}

func TestTabContainerHonoursEnabledDefaultTab(t *testing.T) {
	container := &TabContainerConcrete{
		BaseFormFieldLayoutConcrete: &field.BaseFormFieldLayoutConcrete{
			Fields: []field.IField{
				testTab("profile", false),
				testTab("preferences", false),
			},
		},
		DefaultTabStr: "preferences",
	}

	if got := container.GetDefaultTabKey(); got != "preferences" {
		t.Fatalf("default tab: got %q want preferences", got)
	}
}

func TestTabContainerFallsBackWhenDefaultTabIsDisabled(t *testing.T) {
	container := &TabContainerConcrete{
		BaseFormFieldLayoutConcrete: &field.BaseFormFieldLayoutConcrete{
			Fields: []field.IField{
				testTab("profile", false),
				testTab("legacy", true),
			},
		},
		DefaultTabStr: "legacy",
	}

	if got := container.GetDefaultTabKey(); got != "profile" {
		t.Fatalf("disabled default tab should fall back to the first enabled tab, got %q", got)
	}
}
