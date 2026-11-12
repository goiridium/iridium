package table_test

import (
	"context"
	"fmt"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableAction "github.com/goiridium/iridium/core/table/action"
	"github.com/goiridium/iridium/network/wrapper"
)

// checkedRowsDriver is an app's driver built on a built-in one, with a check
// of its own on every record read: row 2 is not this user's.
type checkedRowsDriver struct {
	*slicedriver.SliceDriver[renderedTableModel]
}

func (d checkedRowsDriver) FindByID(ctx context.Context, id string, relations ...string) (*renderedTableModel, error) {
	if id == "2" {
		return nil, fmt.Errorf("row %s is not yours: %w", id, driver.ErrNotFound)
	}
	return d.SliceDriver.FindByID(ctx, id, relations...)
}

// A driver embedding a built-in driver inherits its FindByIDs, so a bulk
// action loaded the selection through it and never ran the FindByID the
// driver overrides: a record its check refused was acted on. The one-query
// path is now taken only when FindByIDs is the driver's own, and such a
// driver is asked row by row.
func TestBulkActionRunsAWrappingDriversFindByID(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "a"}, {ID: 2, Status: "b"}, {ID: 3, Status: "c"}}
	d := checkedRowsDriver{slicedriver.NewSliceDriver(&rows, nil)}
	defaults.RegisterDefaultViews()
	var got []uint
	definition := table.NewTable[renderedTableModel](d).FEID("events").BulkActions(
		tableAction.NewBulkActionResolvable[renderedTableModel]("archive-all").Driver(d).
			Callback(func(ctx *ctxTable.TableBulkAction[renderedTableModel]) error {
				for _, model := range ctx.Models {
					got = append(got, model.ID)
				}
				return nil
			}))
	mux := http.NewServeMux()
	definition.Actionable.Execute(wrapper.NewGeneralMux(mux))

	form := url.Values{"ids": {"1", "2", "3"}}
	request := httptest.NewRequest(http.MethodPost, "/table/bulk-actions/archive-all", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status %d, body %.200q", response.Code, response.Body.String())
	}
	if fmt.Sprint(got) != "[1 3]" {
		t.Errorf("the action got rows %v, want [1 3]: the driver's FindByID refuses row 2", got)
	}
	if trigger := response.Header().Get("HX-Trigger"); !strings.Contains(trigger, "warning") {
		t.Errorf("HX-Trigger %q: the refused row gave no warning", trigger)
	}
}
