package form_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type paletteModel struct {
	ID     uint
	Title  string
	Colour string
}

// saveWithoutColour renders an edit form for a row whose Colour is stored,
// then submits it with a new Title and no value for Colour, as the browser
// does for an empty or cleared colour field. It returns the response and the
// stored row.
func saveWithoutColour(t *testing.T, slug, stored string) (*httptest.ResponseRecorder, paletteModel) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[paletteModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []paletteModel{{ID: 1, Title: "Logo", Colour: stored}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	definition := form.NewForm[paletteModel](d).FEID(slug).Operation("edit").Schema(
		components.NewInputResolvable[paletteModel, string]("Title"),
		components.NewColorResolvable[paletteModel, string]("Colour"),
	)
	resolvable := form.NewFormResolvable(slug+"/{id}", definition).Action(func(ctx *ctxForm.FormSubmit[paletteModel]) error {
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

// A colour input always holds a colour, so an empty colour field showed and
// posted black, and the server compared it as black. An empty field's input
// has no name now, so it sends nothing: a form whose empty colour sends
// nothing saves with it still empty, and a colour the user cleared saves
// empty.
func TestAColourThatSendsNothingIsEmpty(t *testing.T) {
	response, row := saveWithoutColour(t, "palette-empty", "")
	if response.Code != http.StatusOK || row.Title != "Logo 2" || row.Colour != "" {
		t.Fatalf("an empty colour: status %d (%s), saved %+v; want 200 and Colour still empty", response.Code, firstBodyLine(response.Body.String()), row)
	}
	response, row = saveWithoutColour(t, "palette-cleared", "#FF8800")
	if response.Code != http.StatusOK || row.Title != "Logo 2" || row.Colour != "" {
		t.Fatalf("a cleared colour: status %d (%s), saved %+v; want 200 and Colour empty", response.Code, firstBodyLine(response.Body.String()), row)
	}
}
