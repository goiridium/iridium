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
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// An inline-editable column excluded for the current request is not rendered,
// so its cells cannot be edited from the table. Its update route must not
// accept edits either: an app hiding a column from some users with
// ExcludeFn/IncludeFn would otherwise still let them change it by posting to
// the route directly, as long as the column's AuthorizeUsing check (written
// for the users who do see it) passes.
func TestInlineUpdateOfAnExcludedColumnIsNotFound(t *testing.T) {
	for _, excluded := range []bool{false, true} {
		t.Run(map[bool]string{false: "included", true: "excluded"}[excluded], func(t *testing.T) {
			defaults.RegisterDefaultViews()
			batch.RegisterUserType[renderedTableModel]()
			rows := []renderedTableModel{{ID: 1, Status: "open"}}
			updates := 0
			definition := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, &sync.RWMutex{})).
				FEID("events").
				Columns(tableComponents.NewSelectColumnResolvable[renderedTableModel]("Status").
					Options([]collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "closed", Value: "Closed"}}).
					ExcludeFn(func(*ctxDriver.Column) bool { return excluded }).
					AuthorizeUsing(func(*ctxTable.InlineEdit[renderedTableModel]) bool { return true }).
					UpdateUsing(func(state string, ctx *ctxTable.InlineEdit[renderedTableModel]) error {
						updates++
						ctx.Model.Status = state
						_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
						return err
					}))
			mux := http.NewServeMux()
			table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))

			form := url.Values{"Status": []string{"closed"}}
			req := httptest.NewRequest(http.MethodPost, "/events/table/inline/Status/1?feid=events", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, req)

			if !excluded {
				if recorder.Code != http.StatusOK || updates != 1 || rows[0].Status != "closed" {
					t.Fatalf("included column: status %d, updates %d, value %q; want 200, 1, closed", recorder.Code, updates, rows[0].Status)
				}
				return
			}
			if recorder.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404 for an excluded column", recorder.Code)
			}
			if updates != 0 || rows[0].Status != "open" {
				t.Fatalf("excluded column was updated: updates %d, value %q", updates, rows[0].Status)
			}
		})
	}
}
