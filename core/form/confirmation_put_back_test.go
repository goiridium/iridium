package form_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type putBackModel struct {
	ID   uint
	Text string
	Kind string
	On   bool
}

// A save that asks for confirmation keeps what was sent in the form's draft.
// When it was cancelled and a value put back, that value passed for one the
// user had left alone, and the save stored the one they had taken back.
func TestAValuePutBackAfterACancelledConfirmationIsSaved(t *testing.T) {
	stored := putBackModel{ID: 1, Text: "Job 1", Kind: "paint", On: true}
	kinds := []collections.Pair[string, string]{{Key: "paint", Value: "Paint"}, {Key: "build", Value: "Build"}}
	for name, tc := range map[string]struct {
		field field.IFormFieldResolvable[putBackModel]
		first url.Values
	}{
		"text":           {field: fields.NewInput[putBackModel]("Text"), first: url.Values{"Text": {"Job 2"}}},
		"text, cleared":  {field: fields.NewInput[putBackModel]("Text"), first: url.Values{"Text": {""}}},
		"a text area":    {field: fields.NewTextArea[putBackModel]("Text"), first: url.Values{"Text": {"Job 2"}}},
		"a select":       {field: fields.NewSelect[putBackModel]("Kind").Options(kinds), first: url.Values{"Kind": {"build"}}},
		"a switch":       {field: fields.NewSwitch[putBackModel]("On"), first: url.Values{"On": {"false"}}},
		"left as it was": {field: fields.NewInput[putBackModel]("Text"), first: url.Values{}},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[putBackModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []putBackModel{stored}
			definition := form.New[putBackModel](slicedriver.New(&rows, nil)).
				ID("put-back").
				Operation("edit").
				Schema(tc.field).
				RequiresConfirmation()
			mux := http.NewServeMux()
			form.RegisterRoutes(form.NewFormResolvable("put-back/{id}", definition), wrapper.NewGeneralMux(mux))

			page, cookies := fillForm(t, mux, "/put-back/1/form")
			action := "/put-back/1/form/action?feid=put-back"
			asked := browserSubmit(t, mux, action, "/put-back/1/edit", page, cookies, tc.first)
			if asked.Code != http.StatusOK || asked.Header().Get("HX-Reswap") != "none" {
				t.Fatalf("the first save: status %d, HX-Reswap %q; want a confirmation", asked.Code, asked.Header().Get("HX-Reswap"))
			}

			// The page still holds its controls, with the draft of the answer.
			again := browserValues(t, page)
			again[form.StateFieldName] = browserValues(t, asked.Body.String())[form.StateFieldName]
			again.Set("_iridium_confirmation", "confirmed")
			saved := postForm(mux, action, "/put-back/1/edit", again, cookies, "")
			if saved.Code != http.StatusOK || rows[0] != stored {
				t.Fatalf("status %d, saved %+v; want status 200, saved %+v", saved.Code, rows[0], stored)
			}
		})
	}
}
