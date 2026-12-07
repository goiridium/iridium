package layout_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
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

// A disabled container (or form) disables every tab beneath it, and only
// tabs that weren't disabled got a panel: the tab buttons showed, greyed and
// inert, over an empty card. Every tab of a disabled container gets its
// panel and a button that switches to it. A tab disabled on its own, in an
// enabled container, still gets neither.
func TestADisabledTabContainerShowsEveryTabsContent(t *testing.T) {
	container := tabsOf("Account", "", "Profile", "Billing")
	container.DisabledBool = true
	for _, f := range container.Fields {
		f.(*tabs.TabConcrete).DisabledBool = true
	}
	doc := renderTabs(t, container)
	if got := doc.Find("[role=tabpanel]").Length(); got != 2 {
		t.Errorf("disabled container rendered %d panels, want 2", got)
	}
	if got := doc.Find("[role=tab][disabled]").Length(); got != 0 {
		t.Errorf("disabled container rendered %d disabled tab buttons, want 0", got)
	}
	if doc.Find(".ir-tabs-disabled").Length() != 0 {
		t.Error("disabled container still blocks clicks on its tab buttons")
	}

	container = tabsOf("Account", "", "Profile", "Billing")
	container.Fields[1].(*tabs.TabConcrete).DisabledBool = true
	doc = renderTabs(t, container)
	if got := doc.Find("[role=tabpanel]").Length(); got != 1 {
		t.Errorf("one disabled tab: %d panels, want 1", got)
	}
	if got := doc.Find("[role=tab][disabled]").Length(); got != 1 {
		t.Errorf("one disabled tab: %d disabled tab buttons, want 1", got)
	}
}

type tabsViewModel struct {
	Name string
}

// The same through a real form: a record's view page runs the view
// operation, which disables the whole form, and its tabs showed no fields.
func TestTabsShowTheirFieldsOnAViewPage(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	batch.RegisterUserType[tabsViewModel]()
	for _, op := range []enum.FormOperation{enum.FormOperationEdit, enum.FormOperationView} {
		ctx := ctxform.NewFormSubmitContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder(), &tabsViewModel{}, op, nil)
		state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
		ctx.SetState(state)
		definition := form.New[tabsViewModel](nil).Schema(
			tabs.NewTabContainer[tabsViewModel]("Tabs").Schema(
				tabs.NewTab[tabsViewModel]("General").Schema(display.NewText[tabsViewModel]("Name")),
			),
		)
		manager := form.NewFormLifecycleManager(definition.Resolve(ctx), ctx, options.NewIgnoreAllFieldValidation(), state)
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		var rendered bytes.Buffer
		for _, f := range result.FieldsMap {
			if container, ok := f.(*tabs.TabContainerConcrete); ok {
				if err := container.Component().Render(context.Background(), &rendered); err != nil {
					t.Fatalf("%s: %v", op, err)
				}
			}
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(rendered.String()))
		if err != nil {
			t.Fatal(err)
		}
		if doc.Find(`[role=tabpanel] [data-display="text"]`).Length() != 1 {
			t.Errorf("%s: the tab's field isn't shown", op)
		}
	}
}
