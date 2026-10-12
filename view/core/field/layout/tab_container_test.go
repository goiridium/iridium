package layout_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/layout/tabs"
	"github.com/iridiumgo/iridium/view/core/field/layout"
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
