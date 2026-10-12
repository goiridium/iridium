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
	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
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

// wizardSteps is a three-step wizard; build changes it before it renders.
func wizardSteps(build func(*wizard.WizardResolvable[wizardRenderModel])) *wizard.WizardResolvable[wizardRenderModel] {
	w := wizard.NewWizardResolvable[wizardRenderModel]("Wizard").Schema(
		wizard.NewWizardStepResolvable[wizardRenderModel]("Basics").
			Schema(components.NewInputResolvable[wizardRenderModel, string]("Name")),
		wizard.NewWizardStepResolvable[wizardRenderModel]("Location").
			Schema(components.NewInputResolvable[wizardRenderModel, string]("Region")),
		wizard.NewWizardStepResolvable[wizardRenderModel]("Details").
			Schema(components.NewInputResolvable[wizardRenderModel, string]("Description")),
	)
	if build != nil {
		build(w)
	}
	return w
}

// renderWizardForm renders definition's create form as a request would and
// returns the page.
func renderWizardForm(t *testing.T, definition *form.FormDefinitionResolvable[wizardRenderModel]) *goquery.Document {
	t.Helper()
	previous, previousStore := config.Config, auth.Store
	t.Cleanup(func() { config.Config, auth.Store = previous, previousStore })
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	viewdefaults.RegisterDefaultViews()

	definition.Operation(enum.FormOperationCreate.String()).
		Action(func(*ctxForm.FormSubmit[wizardRenderModel]) error { return nil })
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
	doc := renderWizardForm(t, form.NewForm[wizardRenderModel](nil).Schema(wizardSteps(nil)))
	if doc.Find("[data-form-footer]").Length() != 1 {
		t.Fatal("the form rendered no footer of its own")
	}
	selector := stylesheetSelector(t, "Hide the form's own footer when a wizard is in the form")
	if doc.Find(selector).Length() != 1 {
		t.Fatalf("the stylesheet hides %q, which matches nothing in the rendered form", selector)
	}
}
