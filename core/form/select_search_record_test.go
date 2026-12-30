package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// A form whose model comes from FillModel searched its remote selects with
// no record: the search route took the form for one with none, so a select
// shown because of its record (a HiddenFn reading ctx.Record()) refused its
// own search.
func TestASelectSearchSeesTheRecordFromFillModel(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[remoteSelectModel]()
	viewdefaults.RegisterDefaultViews()

	owner := fields.NewSelect[remoteSelectModel]("Owner").
		Searchable().
		SearchResultsUsing(func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
			return []collections.Pair[string, string]{{Key: "u-7", Value: "Grace"}}, nil
		}).
		HiddenFn(func(ctx *ctxform.Field[remoteSelectModel]) (bool, error) {
			record, err := ctx.Record()
			return record == nil, err
		})
	definition := form.New[remoteSelectModel](nil).
		ID("assign").
		FillModel(func(*ctxform.FormSubmit[remoteSelectModel]) (*remoteSelectModel, error) {
			return &remoteSelectModel{ID: 3}, nil
		}).
		Schema(owner)
	resolvable := form.NewFormResolvable("assign", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulForm(t, resolvable, "/assign/form")

	body := url.Values{"q": {"Gr"}, form.StateFieldName: {checkpoint.StateTokenStr}}
	request := httptest.NewRequest(http.MethodPost, "/assign/form/search?feid=assign&field=Owner", strings.NewReader(body.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `data-option-key="u-7"`) {
		t.Fatalf("search answered %d without the option: %q", response.Code, firstBodyLine(response.Body.String()))
	}
}
