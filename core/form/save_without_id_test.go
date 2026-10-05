package form_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// logEntryModel has no ID: a store that keeps it (an append-only log, a
// table without a primary key) gives the saved record no identity.
type logEntryModel struct {
	Message string
}

// appendOnlyDriver stores every created entry as it is.
type appendOnlyDriver struct {
	*slicedriver.SliceDriver[logEntryModel]
	stored *[]logEntryModel
}

func (d appendOnlyDriver) Create(_ context.Context, entries ...*logEntryModel) ([]*logEntryModel, error) {
	for _, entry := range entries {
		*d.stored = append(*d.stored, *entry)
	}
	return entries, nil
}

// Saving a model without an ID stored it and then failed moving the draft
// to the new record ("record identity cannot be empty"): the user saw an
// error for a record that was stored, and a retry stored it twice.
func TestSavingAModelWithoutAnIDSucceeds(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[logEntryModel]()
	viewdefaults.RegisterDefaultViews()
	var rows []logEntryModel
	store := appendOnlyDriver{SliceDriver: slicedriver.NewSliceDriver(&[]logEntryModel{}, nil), stored: &rows}
	definition := form.NewForm[logEntryModel](store).
		FEID("log").
		Operation("create").
		Schema(components.NewInputResolvable[logEntryModel, string]("Message"))
	resolvable := form.NewFormResolvable("log", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/log/form", nil))

	request := statefulFormRequest[logEntryModel](t, http.MethodPost, "/log/form/action?feid=log", checkpoint, cookies, "",
		url.Values{"Message": {"started"}}, []string{"Message"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/log/create")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK || len(rows) != 1 || rows[0].Message != "started" {
		t.Fatalf("status %d %q, rows %+v; want one stored entry and a successful save", response.Code, firstBodyLine(response.Body.String()), rows)
	}
}
