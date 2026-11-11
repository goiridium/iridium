package layout_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/view/core/field/layout"
)

func tabsOf(name, label string, tabNames ...string) *tabs.TabContainerConcrete {
	container := &tabs.TabContainerConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name)}
	container.LabelStr = label
	for _, tabName := range tabNames {
		tab := &tabs.TabConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(tabName)}
		tab.LabelStr = tabName
		container.Fields = append(container.Fields, tab)
	}
	return container
}

func renderTabs(t *testing.T, containers ...*tabs.TabContainerConcrete) *goquery.Document {
	t.Helper()
	viewdefaults.RegisterDefaultViews()
	var rendered bytes.Buffer
	for _, container := range containers {
		if err := layout.NewTabContainer(container).Component().Render(context.Background(), &rendered); err != nil {
			t.Fatalf("render tabs: %v", err)
		}
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(rendered.String()))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// FormTabs("...").Label("Settings") promised a title beside the tab strip,
// but the view rendered only each tab's label. The title is shown, and the
// tab strip is labelled by it.
func TestATabContainersLabelIsShown(t *testing.T) {
	doc := renderTabs(t, tabsOf("Account", "Settings", "Profile", "Billing"))
	title := doc.Find(".ir-tabs-title")
	if title.Text() != "Settings" {
		t.Fatalf("title %q, want Settings", title.Text())
	}
	id, _ := title.Attr("id")
	if labelledBy, _ := doc.Find("[role=tablist]").Attr("aria-labelledby"); id == "" || labelledBy != id {
		t.Errorf("tablist aria-labelledby %q, title id %q", labelledBy, id)
	}
	if doc := renderTabs(t, tabsOf("Account", "", "Profile")); doc.Find(".ir-tabs-title").Length() != 0 {
		t.Error("a container without a label rendered a title")
	}
}

// A tab panel's id was its tab's id as JSON (tabpanel-"Profile"), which
// querySelector refuses, and wasn't scoped to its container, so two
// containers (or repeater rows) with the same tab names repeated ids. The
// buttons had no id and the panels no aria-labelledby. Ids are now plain,
// scoped to the container's tree path, and link each button and panel.
func TestTabIdsAreUniqueAndLinkButtonsToPanels(t *testing.T) {
	first := tabsOf("Account", "", "Profile", "Billing")
	first.TreePathStr = "Rows[0].Account"
	second := tabsOf("Account", "", "Profile", "Billing")
	second.TreePathStr = "Rows[1].Account"
	doc := renderTabs(t, first, second)

	seen := map[string]bool{}
	doc.Find("[role=tab]").Each(func(_ int, button *goquery.Selection) {
		id, _ := button.Attr("id")
		panelID, _ := button.Attr("aria-controls")
		for _, value := range []string{id, panelID} {
			if value == "" || strings.ContainsAny(value, `"'[]. `) {
				t.Errorf("unusable id %q", value)
			}
			if seen[value] {
				t.Errorf("id %q is repeated", value)
			}
			seen[value] = true
		}
		panel := doc.Find("#" + panelID)
		if panel.Length() != 1 {
			t.Errorf("aria-controls %q names %d panels", panelID, panel.Length())
		}
		if labelledBy, _ := panel.Attr("aria-labelledby"); labelledBy != id {
			t.Errorf("panel %q is labelled by %q, want its button %q", panelID, labelledBy, id)
		}
		if tabID, _ := button.Attr("data-tab-id"); !strings.HasPrefix(tabID, `"`) {
			t.Errorf("data-tab-id %q is no longer the JSON the scripts parse", tabID)
		}
	})
	if len(seen) != 8 {
		t.Errorf("%d ids for 4 tabs in 2 containers, want 8", len(seen))
	}
}
