package tabs

import (
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field"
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
	container := containerOf("preferences", testTab("profile", false), testTab("preferences", false))

	if got := container.GetDefaultTabKey(); got != "preferences" {
		t.Fatalf("default tab: got %q want preferences", got)
	}
}

func TestTabContainerFallsBackWhenDefaultTabIsDisabled(t *testing.T) {
	container := containerOf("legacy", testTab("profile", false), testTab("legacy", true))

	if got := container.GetDefaultTabKey(); got != "profile" {
		t.Fatalf("disabled default tab should fall back to the first enabled tab, got %q", got)
	}
}

func hiddenTab(id string) *TabConcrete {
	tab := testTab(id, false)
	tab.HiddenBool = true
	return tab
}

func containerOf(defaultTab string, tabs ...*TabConcrete) *TabContainerConcrete {
	fields := make([]field.IField, 0, len(tabs))
	for _, tab := range tabs {
		fields = append(fields, tab)
	}
	return &TabContainerConcrete{
		BaseFormFieldLayoutConcrete: &field.BaseFormFieldLayoutConcrete{
			BaseFormFieldConcrete: field.BaseFormFieldConcrete{
				BaseFieldConcrete: &field.BaseFieldConcrete{IDStr: "tabs", NameStr: "Tabs"},
			},
			Fields: fields,
		},
		DefaultTabStr: defaultTab,
	}
}

// A default tab that is hidden for this request (HiddenFn/VisibleFn) was still
// chosen, so the form opened on a panel with no tab button and no content.
func TestTabContainerSkipsHiddenTabs(t *testing.T) {
	container := containerOf("advanced", testTab("general", false), hiddenTab("advanced"), testTab("other", false))
	if got := container.GetDefaultTabKey(); got != "general" {
		t.Fatalf("hidden default tab should fall back to the first visible tab, got %q", got)
	}

	container = containerOf("", hiddenTab("advanced"), testTab("general", false))
	if got := container.GetDefaultTabKey(); got != "general" {
		t.Fatalf("without a default, the first visible tab should open, got %q", got)
	}

	var visible []string
	for _, tab := range containerOf("", testTab("general", false), hiddenTab("advanced"), testTab("other", true)).VisibleTabs() {
		visible = append(visible, tab.GetID())
	}
	if strings.Join(visible, ",") != "general,other" {
		t.Fatalf("visible tabs = %v, want general,other (hidden tabs get no button; disabled ones do)", visible)
	}
}

// A default tab key that matches no tab (a typo, or a DefaultTabFn returning a
// stale key) asserted, and then dereferenced the missing tab: a panic in
// development and a nil-pointer panic in production.
func TestTabContainerFallsBackWhenDefaultTabDoesNotExist(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = true
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })

	container := containerOf("removed", testTab("general", false), testTab("other", false))
	if got := container.GetDefaultTabKey(); got != "general" {
		t.Fatalf("unknown default tab should fall back to the first tab, got %q", got)
	}

	if got := containerOf("removed", testTab("general", true)).GetDefaultTabKey(); got != "" {
		t.Fatalf("no usable tab should give no default, got %q", got)
	}
}

// A tab's id is its name with spaces and dots turned into underscores, and
// DefaultTab was compared with the id: DefaultTab("My Tab") logged "does not
// match any tab" and opened the first tab. The declared name works now, and
// so does the id.
func TestTabContainerDefaultTabTakesTheTabsName(t *testing.T) {
	for _, name := range []string{"My Tab", "My_Tab"} {
		container := containerOf(name, testTab("Profile", false), testTab("My_Tab", false))
		if got := container.GetDefaultTabKey(); got != "My_Tab" {
			t.Fatalf("DefaultTab(%q) opened %q, want My_Tab", name, got)
		}
	}
}

// A record's view page disables its whole form, and a disabled container
// disables every tab beneath it. Every tab counted as unusable, so no tab
// opened and none showed its fields. A disabled container's tabs can all be
// read, while a tab disabled on its own in an enabled container still can't.
func TestADisabledContainersTabsCanStillBeOpened(t *testing.T) {
	container := containerOf("billing", testTab("profile", true), testTab("billing", true))
	container.DisabledBool = true

	if got := container.GetDefaultTabKey(); got != "billing" {
		t.Fatalf("disabled container opened %q, want its default tab billing", got)
	}
	if container.TabUnvisitable(container.VisibleTabs()[0]) {
		t.Error("a tab of a disabled container counted as unvisitable")
	}

	container.DisabledBool = false
	if !container.TabUnvisitable(container.VisibleTabs()[0]) {
		t.Error("a disabled tab in an enabled container counted as visitable")
	}
}
