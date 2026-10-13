package form_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type swatchModel struct {
	ID     uint
	Title  string
	Colour string
}

// saveSwatch renders an edit form holding colour, then submits it with a new
// Title and no value at all for Colour, as a browser does when a custom
// component sends nothing under the field's name. It returns the response and
// the stored row.
func saveSwatch(t *testing.T, slug string, colour *components.CustomResolvable[swatchModel]) (*httptest.ResponseRecorder, swatchModel) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[swatchModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []swatchModel{{ID: 1, Title: "Logo", Colour: "blue"}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	definition := form.NewForm[swatchModel](d).FEID(slug).Operation("edit").Schema(
		components.NewInputResolvable[swatchModel, string]("Title"),
		colour,
	)
	resolvable := form.NewFormResolvable(slug+"/{id}", definition).Action(func(ctx *ctxForm.FormSubmit[swatchModel]) error {
		_, err := ctx.Save()
		return err
	})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	render := httptest.NewRequest(http.MethodGet, "/"+slug+"/1/form", nil)
	render.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, render)
	meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Touched: []string{"Title"}})
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		form.StateFieldName: {checkpoint.StateTokenStr},
		form.MetaFieldName:  {string(meta)},
		"Title":             {"Logo 2"},
	}
	request := httptest.NewRequest(http.MethodPost, "/"+slug+"/1/form/action?feid="+slug, bytes.NewBufferString(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/"+slug+"/1/edit")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response, rows[0]
}

// A custom field whose component sends nothing under its name (display-only
// markup, radios with nothing picked, an unchecked checkbox) made every submit
// of its form fail with "This form can no longer be continued". The stored
// value is now kept, and ClearWhenOmitted empties it instead.
func TestAnOmittedCustomControlKeepsOrClearsItsValue(t *testing.T) {
	display := components.NewCustomResolvable[swatchModel]("Colour").Component(templ.Raw("<p>display only</p>"))
	response, row := saveSwatch(t, "swatch-display", display)
	if response.Code != http.StatusOK || row.Title != "Logo 2" || row.Colour != "blue" {
		t.Fatalf("display-only custom field: status %d (%s), saved %+v; want 200 and Colour kept", response.Code, firstBodyLine(response.Body.String()), row)
	}

	checkbox := components.NewCustomResolvable[swatchModel]("Colour").ClearWhenOmitted().
		Component(templ.Raw(`<input type="checkbox" name="Colour" value="blue">`))
	response, row = saveSwatch(t, "swatch-checkbox", checkbox)
	if response.Code != http.StatusOK || row.Title != "Logo 2" || row.Colour != "" {
		t.Fatalf("unchecked checkbox with ClearWhenOmitted: status %d (%s), saved %+v; want 200 and Colour cleared", response.Code, firstBodyLine(response.Body.String()), row)
	}
}
