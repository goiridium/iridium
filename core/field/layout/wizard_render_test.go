package layout_test

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
	"github.com/gorilla/sessions"
)

type wizardRenderModel struct {
	ID          uint
	Name        string
	Region      string
	Description string
}

func init() {
	batch.RegisterUserType[wizardRenderModel]()
}

// wizardSteps is a three-step wizard with the steps at disabled disabled.
func wizardSteps(disabled ...int) *wizard.WizardResolvable[wizardRenderModel] {
	steps := []*wizard.WizardStepResolvable[wizardRenderModel]{
		wizard.NewWizardStep[wizardRenderModel]("Basics").
			Schema(fields.NewInput[wizardRenderModel]("Name")),
		wizard.NewWizardStep[wizardRenderModel]("Location").
			Schema(fields.NewInput[wizardRenderModel]("Region")),
		wizard.NewWizardStep[wizardRenderModel]("Details").
			Schema(fields.NewInput[wizardRenderModel]("Description")),
	}
	for _, index := range disabled {
		steps[index].Disabled()
	}
	return wizard.NewWizard[wizardRenderModel]("Wizard").Schema(steps[0], steps[1], steps[2])
}

// renderWizardForm renders definition's create form as a request would and
// returns the page.
func renderWizardForm(t *testing.T, definition *form.FormDefinitionResolvable[wizardRenderModel]) *goquery.Document {
	t.Helper()
	previous, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previous); auth.Store = previousStore })
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	viewdefaults.RegisterDefaultViews()

	definition.Operation(enum.FormOperationCreate.String()).
		Action(func(*ctxform.FormSubmit[wizardRenderModel]) error { return nil })
	mux := http.NewServeMux()
	form.RegisterRoutes(form.NewFormResolvable("wizard", definition), wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/wizard/form", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("render: status %d, body %q", response.Code, response.Body.String())
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(response.Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// stylesheetSelector returns the selector of the first rule in
// static/iridium.css after the comment that contains marker.
func stylesheetSelector(t *testing.T, marker string) string {
	t.Helper()
	file, err := os.Open("../../../static/iridium.css")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	found := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, marker) {
			found = true
			continue
		}
		if found && strings.HasSuffix(line, "{") && !strings.HasPrefix(line, "/*") && !strings.HasPrefix(line, "@") {
			return strings.TrimSpace(strings.TrimSuffix(line, "{"))
		}
	}
	t.Fatalf("no rule after %q in static/iridium.css", marker)
	return ""
}

// The stylesheet hid the form's own footer under a wizard with
// ".ir-form:has([data-form-hide-footer-when-wizard]) > footer", but the form
// renders its footer as a div, so a wizard's form showed the form's Submit
// as well as the wizard's. The rule's selector matches the footer the form
// renders.
func TestTheStylesheetHidesTheFormsFooterUnderAWizard(t *testing.T) {
	doc := renderWizardForm(t, form.New[wizardRenderModel](nil).Schema(wizardSteps()))
	if doc.Find("[data-form-footer]").Length() != 1 {
		t.Fatal("the form rendered no footer of its own")
	}
	selector := stylesheetSelector(t, "Hide the form's own footer when a wizard is in the form")
	if doc.Find(selector).Length() != 1 {
		t.Fatalf("the stylesheet hides %q, which matches nothing in the rendered form", selector)
	}
}

// A guided wizard's markers had no click handler, so a step already visited
// couldn't be reopened from its marker, and no marker answered Enter or
// Space; a disabled step's marker looked like the others. Every marker is a
// button for the mouse and the keyboard, and a step disabled inside an
// enabled wizard is marked so it can't be visited. In a disabled form (a
// record's view page), every step can still be read.
func TestWizardMarkersOpenStepsFromTheMouseAndKeyboard(t *testing.T) {
	doc := renderWizardForm(t, form.New[wizardRenderModel](nil).Schema(wizardSteps(1)))
	markers := doc.Find(".ir-wizard-step-marker")
	if markers.Length() != 3 {
		t.Fatalf("%d markers, want 3", markers.Length())
	}
	markers.Each(func(i int, marker *goquery.Selection) {
		goTo := "go(" + string(rune('0'+i)) + ")"
		for _, attr := range []string{"@click", "@keydown.enter.prevent", "@keydown.space.prevent"} {
			if got, _ := marker.Attr(attr); got != goTo {
				t.Errorf("marker %d: %s=%q, want %q", i, attr, got, goTo)
			}
		}
		if role, _ := marker.Attr("role"); role != "button" {
			t.Errorf("marker %d has role %q, want button", i, role)
		}
		if tabindex, _ := marker.Attr("tabindex"); tabindex != "0" {
			t.Errorf("marker %d can't be focused", i)
		}
		_, disabled := marker.Attr("data-step-disabled")
		if disabled != (i == 1) {
			t.Errorf("marker %d data-step-disabled %v, want %v", i, disabled, i == 1)
		}
	})
	if _, disabled := doc.Find(`.ir-wizard-step-content[data-step-index="1"]`).Attr("data-step-disabled"); !disabled {
		t.Error("the disabled step's content isn't marked disabled")
	}

	readOnly := renderWizardForm(t, form.New[wizardRenderModel](nil).Disabled().Schema(wizardSteps()))
	if n := readOnly.Find("[data-step-disabled]").Length(); n != 0 {
		t.Errorf("a disabled form marks %d steps unvisitable; its steps must stay readable", n)
	}
}

// The wizard's Submit fell back to "Submit", not to the form's SubmitLabel as
// its doc comment says, and rendered in a disabled form (a record's view
// page) and in a disabled wizard. It takes the form's label unless it has
// its own, and shows only where the form would show a submit.
func TestTheWizardsSubmitFollowsTheForm(t *testing.T) {
	submit := func(definition *form.FormDefinitionResolvable[wizardRenderModel]) (string, bool) {
		t.Helper()
		button := renderWizardForm(t, definition).Find(".ir-wizard-btn-submit")
		return strings.TrimSpace(button.Text()), button.Length() == 1
	}
	if text, shown := submit(form.New[wizardRenderModel](nil).SubmitLabel("Create city").Schema(wizardSteps())); !shown || text != "Create city" {
		t.Errorf("with the form's label: shown %v, text %q; want Create city", shown, text)
	}
	if text, shown := submit(form.New[wizardRenderModel](nil).SubmitLabel("Create city").Schema(wizardSteps().SubmitLabel("Finish"))); !shown || text != "Finish" {
		t.Errorf("with the wizard's own label: shown %v, text %q; want Finish", shown, text)
	}
	if _, shown := submit(form.New[wizardRenderModel](nil).Disabled().Schema(wizardSteps())); shown {
		t.Error("a disabled form's wizard shows a Submit")
	}
	if _, shown := submit(form.New[wizardRenderModel](nil).Schema(wizardSteps().Disabled())); shown {
		t.Error("a disabled wizard shows a Submit")
	}
}

// A wizard step rendered its fields one under another: SchemaColumns on the
// step and ColumnSpan on its fields did nothing. A step lays its fields out in
// a grid, as a tab does.
func TestAWizardStepLaysItsFieldsOutInAGrid(t *testing.T) {
	step := wizard.NewWizardStep[wizardRenderModel]("Basics").SchemaColumnsFixed(2).Schema(
		fields.NewInput[wizardRenderModel]("Name"),
		fields.NewInput[wizardRenderModel]("Region"),
		fields.NewInput[wizardRenderModel]("Description").ColumnSpanFull(),
	)
	doc := renderWizardForm(t, form.New[wizardRenderModel](nil).Schema(
		wizard.NewWizard[wizardRenderModel]("Wizard").Schema(step)))
	grid := doc.Find("section.ir-wizard-step-content [data-grid]")
	if grid.Length() != 1 || !grid.HasClass("grid-cols-2") {
		t.Fatalf("the step has %d grids, class %q; want one with grid-cols-2", grid.Length(), grid.AttrOr("class", ""))
	}
	for name, want := range map[string]string{"Name": "col-span-1", "Description": "col-span-2"} {
		item := grid.Find(`[data-grid-item]:has(input[name="` + name + `"])`)
		if !item.HasClass(want) {
			t.Errorf("%s spans %q, want %s", name, item.AttrOr("class", ""), want)
		}
	}
}

// FormTabs and FormWizard accepted SchemaColumns and ignored them. Each tab or
// step without columns of its own takes the container's; one with its own
// keeps them.
func TestTabsAndWizardsPassTheirSchemaColumnsToTheirTabsAndSteps(t *testing.T) {
	wizardDoc := renderWizardForm(t, form.New[wizardRenderModel](nil).Schema(
		wizard.NewWizard[wizardRenderModel]("Wizard").SchemaColumnsFixed(3).Schema(
			wizard.NewWizardStep[wizardRenderModel]("Basics").Schema(fields.NewInput[wizardRenderModel]("Name")),
			wizard.NewWizardStep[wizardRenderModel]("Details").SchemaColumnsFixed(2).Schema(fields.NewInput[wizardRenderModel]("Description")),
		)))
	grids := wizardDoc.Find("section.ir-wizard-step-content [data-grid]")
	if grids.Length() != 2 || !grids.Eq(0).HasClass("grid-cols-3") || !grids.Eq(1).HasClass("grid-cols-2") {
		t.Errorf("wizard step grids %q, %q; want grid-cols-3 from the wizard, then the step's own grid-cols-2",
			grids.Eq(0).AttrOr("class", ""), grids.Eq(1).AttrOr("class", ""))
	}

	tabsDoc := renderWizardForm(t, form.New[wizardRenderModel](nil).Schema(
		tabs.NewTabContainer[wizardRenderModel]("Tabs").SchemaColumnsFixed(3).Schema(
			tabs.NewTab[wizardRenderModel]("Basics").Schema(fields.NewInput[wizardRenderModel]("Name")),
			tabs.NewTab[wizardRenderModel]("Details").SchemaColumnsFixed(2).Schema(fields.NewInput[wizardRenderModel]("Description")),
		)))
	grids = tabsDoc.Find(".ir-tabs-content [data-grid]")
	if grids.Length() != 2 || !grids.Eq(0).HasClass("grid-cols-3") || !grids.Eq(1).HasClass("grid-cols-2") {
		t.Errorf("tab grids %q, %q; want grid-cols-3 from the container, then the tab's own grid-cols-2",
			grids.Eq(0).AttrOr("class", ""), grids.Eq(1).AttrOr("class", ""))
	}
}
