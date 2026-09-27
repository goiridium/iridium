package form_test

import (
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
	"github.com/iridiumgo/iridium/network/wrapper"
)

type typedRangeModel struct {
	ID    uint
	Level int8
}

// A typed state hook receives the field's value as its Go type. A value that
// does not fit that type must be refused, not wrapped around: 300 is not an
// int8, and must never reach the record as 44.
func TestTypedStateHookRefusesAValueOutsideItsType(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[typedRangeModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []typedRangeModel{{ID: 1, Level: 5}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	definition := form.NewForm[typedRangeModel](d).FEID("typed").Operation("edit").Schema(
		components.NewInputResolvable[typedRangeModel, int8]("Level").
			MutateStateBeforeValidate(func(state int8, ctx *ctxForm.Field[typedRangeModel]) (int8, error) {
				return state, nil
			}),
	)
	resolvable := form.NewFormResolvable("typed/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest(http.MethodGet, "/typed/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, req)

	r := statefulFormRequest[typedRangeModel](t, http.MethodPost, "/typed/1/form/action?feid=typed", checkpoint, cookies, "", url.Values{"Level": {"300"}}, []string{"Level"}, nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Current-URL", "/typed/1/edit")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rows[0].Level != 5 {
		t.Fatalf("an out-of-range int8 was saved as %d (status %d)", rows[0].Level, rec.Code)
	}
	if rec.Code != http.StatusUnprocessableEntity || rec.Header().Get("X-Iridium-Validation") != "true" {
		t.Fatalf("an out-of-range int8 was not refused as a validation error: status %d", rec.Code)
	}
}
