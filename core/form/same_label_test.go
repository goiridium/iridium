package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type confirmRowItem struct {
	Secret  string
	Confirm string
}

type confirmModel struct {
	ID       uint
	Password string
	Confirm  string
	Items    []confirmRowItem
}

// Same named the field to match by its path ("Must match the field
// Password"), whatever its label. It names it by its label now, the row
// field's own in a repeater row.
func TestSameNamesTheOtherFieldByItsLabel(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[confirmModel]()
	viewdefaults.RegisterDefaultViews()
	ran := false
	definition := form.NewForm[confirmModel](nil).FEID("confirm").Operation("create").Schema(
		components.NewInputResolvable[confirmModel, string]("Password").Label("Mot de passe"),
		components.NewInputResolvable[confirmModel, string]("Confirm").Rules(rules.Same("Password")),
		repeater.NewRepeaterResolvable[confirmModel]("Items").MinCount(1).Schema(
			components.NewInputResolvable[confirmModel, string]("Secret").Label("Code secret"),
			components.NewInputResolvable[confirmModel, string]("Confirm").Rules(rules.Same("Secret")),
		),
	).Action(func(*ctxForm.FormSubmit[confirmModel]) error {
		ran = true
		return nil
	})
	resolvable := form.NewFormResolvable("confirm", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/confirm/form", nil))
	request := statefulFormRequest[confirmModel](t, http.MethodPost, "/confirm/form/action?feid=confirm", checkpoint, cookies, "",
		url.Values{"Password": {"a"}, "Confirm": {"b"}, "Items[0].Secret": {"x"}, "Items[0].Confirm": {"y"}},
		[]string{"Password", "Confirm", "Items[0].Secret", "Items[0].Confirm"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/confirm/create")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	body := response.Body.String()
	if ran {
		t.Fatal("the form saved with fields that don't match")
	}
	for _, label := range []string{"Mot de passe", "Code secret"} {
		if !strings.Contains(body, "Must match the field "+label) {
			t.Errorf("no message names %q (status %d); body %.300q", label, response.Code, firstBodyLine(body))
		}
	}
}
