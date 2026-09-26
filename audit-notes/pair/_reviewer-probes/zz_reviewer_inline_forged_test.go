package table_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Reviewer probe: an inline select column must only save one of its options.
// OptionsFn is how an app limits which statuses a user may pick.
func TestReviewerInlineSelectRejectsAValueOutsideItsOptions(t *testing.T) {
	defaults.RegisterDefaultViews()
	batch.RegisterUserType[renderedTableModel]()
	rows := []renderedTableModel{{ID: 1, Status: "open"}}
	var saved []string
	definition := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, &sync.RWMutex{})).
		FEID("events").
		Columns(tableComponents.NewSelectColumnResolvable[renderedTableModel]("Status").
			OptionsFn(func(*ctxForm.Field[renderedTableModel]) []collections.Pair[string, string] {
				// A non-admin may only open or close.
				return []collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "closed", Value: "Closed"}}
			}).
			AuthorizeUsing(func(*ctxTable.InlineEdit[renderedTableModel]) bool { return true }).
			UpdateUsing(func(state string, ctx *ctxTable.InlineEdit[renderedTableModel]) error {
				saved = append(saved, state)
				ctx.Model.Status = state
				_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
				return err
			}))
	mux := http.NewServeMux()
	table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))

	form := url.Values{"Status": []string{"approved-by-admin"}}
	req := httptest.NewRequest(http.MethodPost, "/events/table/inline/Status/1?feid=events", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, req)

	t.Logf("status %d, saved %q, stored %q", recorder.Code, saved, rows[0].Status)
	if len(saved) != 0 || rows[0].Status != "open" {
		t.Fatalf("a value outside the options was saved: status %d, UpdateUsing got %q, stored %q", recorder.Code, saved, rows[0].Status)
	}
}
