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

type rvTypedModel struct {
	ID    uint
	Level int8
	Count int
}

// Reviewer probe: what does a user get for a value a typed hook cannot parse?
// Without a hook the int codec answers 422 with a field message.
func TestReviewerTypedHookBadInputStatus(t *testing.T) {
	for name, tc := range map[string]struct {
		hook  bool
		field string
		value string
	}{
		"int8 300, typed hook":    {true, "Level", "300"},
		"int abc, typed hook":     {true, "Count", "abc"},
		"int abc, no hook":        {false, "Count", "abc"},
		"int8 300, no hook":       {false, "Level", "300"},
		"int 12.5, no hook":       {false, "Count", "12.5"},
		"int 1e3, no hook":        {false, "Count", "1e3"},
		"int 99999999999999999999, no hook": {false, "Count", "99999999999999999999"},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[rvTypedModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []rvTypedModel{{ID: 1, Level: 5, Count: 7}}
			level := components.NewInputResolvable[rvTypedModel, int8]("Level")
			count := components.NewInputResolvable[rvTypedModel, int]("Count")
			if tc.hook {
				level.MutateStateBeforeValidate(func(s int8, _ *ctxForm.Field[rvTypedModel]) (int8, error) { return s, nil })
				count.MutateStateBeforeValidate(func(s int, _ *ctxForm.Field[rvTypedModel]) (int, error) { return s, nil })
			}
			definition := form.NewForm[rvTypedModel](slicedriver.NewSliceDriver(&rows, nil)).FEID("typed").Operation("edit").Schema(level, count)
			resolvable := form.NewFormResolvable("typed/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			req := httptest.NewRequest(http.MethodGet, "/typed/1/form", nil)
			req.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, req)
			r := statefulFormRequest[rvTypedModel](t, http.MethodPost, "/typed/1/form/action?feid=typed", checkpoint, cookies, "",
				url.Values{tc.field: {tc.value}}, []string{tc.field}, nil)
			r.Header.Set("HX-Request", "true")
			r.Header.Set("HX-Current-URL", "/typed/1/edit")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, r)
			t.Logf("status %d validation=%q body %q", rec.Code, rec.Header().Get("X-Iridium-Validation"), firstBodyLine(rec.Body.String()))
			if rec.Code >= 500 {
				t.Errorf("user input answered with a server error: %d", rec.Code)
			}
		})
	}
}
