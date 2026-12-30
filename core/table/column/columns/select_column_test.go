package columns_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	coreDriver "github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/request"
	"github.com/goiridium/iridium/network/routes"
)

func TestMain(m *testing.M) {
	defaults.RegisterDefaultViews()
	os.Exit(m.Run())
}

type inlineSelectModel struct {
	ID     uint
	Status string
}

func newInlineSelectColumn(t *testing.T, data *[]inlineSelectModel) (*columns.SelectColumnResolvable[inlineSelectModel], *slicedriver.SliceDriver[inlineSelectModel]) {
	t.Helper()
	driver := slicedriver.New(data, &sync.RWMutex{})
	column := columns.NewSelect[inlineSelectModel]("Status").
		Options([]collections.Pair[string, string]{
			{Key: "draft", Value: "Draft"},
			{Key: "published", Value: "Published"},
		}).
		Required().
		AuthorizeUsing(func(_ *ctxtable.InlineEdit[inlineSelectModel]) bool { return true }).
		UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[inlineSelectModel]) error {
			ctx.Model.Status = state
			_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
			return err
		})
	return column, driver
}

func inlineSelectRequest(value string) *http.Request {
	form := url.Values{"Status": []string{value}}
	req := httptest.NewRequest(http.MethodPost, "/events/table/inline/Status/1?feid=events", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("column", "Status")
	req.SetPathValue(routes.TableRowParam, "1")
	return req
}

func TestSelectColumnInlineUpdateValidatesAndPersists(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	column, driver := newInlineSelectColumn(t, &data)
	recorder := httptest.NewRecorder()

	column.HandleInlineUpdate(recorder, inlineSelectRequest("published"), driver)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if data[0].Status != "published" {
		t.Fatalf("expected model status to update, got %q", data[0].Status)
	}
	if !strings.Contains(recorder.Body.String(), "Published") {
		t.Fatalf("expected refreshed select markup, got %s", recorder.Body.String())
	}
}

func TestNullableSelectColumnInlineUpdatePersistsEmptyValue(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	driver := slicedriver.New(&data, &sync.RWMutex{})
	column := columns.NewSelect[inlineSelectModel]("Status").
		Options([]collections.Pair[string, string]{{Key: "draft", Value: "Draft"}}).
		Nullable().
		AuthorizeUsing(func(_ *ctxtable.InlineEdit[inlineSelectModel]) bool { return true }).
		UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[inlineSelectModel]) error {
			ctx.Model.Status = state
			_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
			return err
		})
	recorder := httptest.NewRecorder()

	column.HandleInlineUpdate(recorder, inlineSelectRequest(""), driver)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if data[0].Status != "" {
		t.Fatalf("expected model status to be cleared, got %q", data[0].Status)
	}
}

func TestSelectColumnInlineUpdateRejectsInvalidOption(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	column, driver := newInlineSelectColumn(t, &data)
	recorder := httptest.NewRecorder()

	column.HandleInlineUpdate(recorder, inlineSelectRequest("not-an-option"), driver)

	if recorder.Code != http.StatusOK {
		t.Fatalf("validation response should render in place, got %d", recorder.Code)
	}
	if data[0].Status != "draft" {
		t.Fatalf("invalid option changed model status to %q", data[0].Status)
	}
	if !strings.Contains(recorder.Body.String(), "ir-validation-message") {
		t.Fatalf("expected an inline validation message, got %s", recorder.Body.String())
	}
}

func TestSelectColumnInlineUpdateRechecksAuthorization(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	column, driver := newInlineSelectColumn(t, &data)
	column.AuthorizeUsing(func(_ *ctxtable.InlineEdit[inlineSelectModel]) bool { return false })
	recorder := httptest.NewRecorder()

	column.HandleInlineUpdate(recorder, inlineSelectRequest("published"), driver)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", recorder.Code)
	}
	if data[0].Status != "draft" {
		t.Fatalf("unauthorized update changed model status to %q", data[0].Status)
	}
}

// goneError declares the status it answers with.
type goneError struct{}

func (goneError) Error() string   { return "the order is gone" }
func (goneError) HTTPStatus() int { return http.StatusGone }

// The errors of an inline edit's callbacks went nowhere: the user saw a
// generic toast, and neither the log nor the app's ErrorReporter said why. A
// save that declares a status is answered with it.
func TestSelectColumnInlineUpdateReportsFailedCallbacks(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	var reported []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reported = append(reported, err) }

	cause := errors.New("ledger unavailable")
	type selectColumn = columns.SelectColumnResolvable[inlineSelectModel]
	failingHook := func(string, *ctxform.Field[inlineSelectModel]) (string, error) { return "", cause }
	failingSave := func(err error) func(*selectColumn) {
		return func(column *selectColumn) {
			column.UpdateUsing(func(string, *ctxtable.InlineEdit[inlineSelectModel]) error { return err })
		}
	}
	tests := []struct {
		name         string
		fail         func(*selectColumn)
		wantStatus   int
		wantReported bool
	}{
		{"save", failingSave(cause), http.StatusInternalServerError, true},
		{"save with a status", failingSave(goneError{}), http.StatusGone, false},
		{"before validation", func(column *selectColumn) { column.MutateStateBeforeValidation(failingHook) }, http.StatusUnprocessableEntity, true},
		{"after update", func(column *selectColumn) { column.AfterStateUpdated(failingHook) }, http.StatusUnprocessableEntity, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reported = nil
			data := []inlineSelectModel{{ID: 1, Status: "draft"}}
			column, driver := newInlineSelectColumn(t, &data)
			test.fail(column)
			recorder := httptest.NewRecorder()

			column.HandleInlineUpdate(recorder, inlineSelectRequest("published"), driver)

			if recorder.Code != test.wantStatus {
				t.Errorf("status %d, want %d", recorder.Code, test.wantStatus)
			}
			if got := len(reported) == 1 && errors.Is(reported[0], cause); got != test.wantReported {
				t.Errorf("reported %v; want the callback's error: %t", reported, test.wantReported)
			}
			if data[0].Status != "draft" {
				t.Errorf("a failed edit stored %q", data[0].Status)
			}
		})
	}
}

type failingInlineDriver struct {
	coreDriver.IDriver[inlineSelectModel]
	err error
}

func (d failingInlineDriver) FindByID(context.Context, string, ...string) (*inlineSelectModel, error) {
	return nil, d.err
}

// An inline edit whose record's lookup the database refused answered as one of
// a row deleted meanwhile does, and both with net/http's own "404 page not
// found", in English whatever the user's language.
func TestSelectColumnInlineUpdateTellsAFailedLookupFromAMissingRecord(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	column, _ := newInlineSelectColumn(t, &data)
	for name, c := range map[string]struct {
		err    error
		status int
		body   string
	}{
		"deleted": {coreDriver.ErrNotFound, http.StatusNotFound, "This record no longer exists. It may have been deleted."},
		"failed":  {errors.New("connection refused"), http.StatusInternalServerError, "Something went wrong"},
	} {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			column.HandleInlineUpdate(recorder, inlineSelectRequest("published"), failingInlineDriver{err: c.err})
			if got := strings.TrimSpace(recorder.Body.String()); recorder.Code != c.status || got != c.body {
				t.Errorf("answered %d %q, want %d %q", recorder.Code, got, c.status, c.body)
			}
		})
	}
}

func TestSelectColumnInlineUpdateReceivesTableRequestAndCanRefreshTable(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	column, driver := newInlineSelectColumn(t, &data)
	var tableRequest request.TableRequest
	column.UpdateUsing(func(_ string, ctx *ctxtable.InlineEdit[inlineSelectModel]) error {
		tableRequest = ctx.TableRequest
		ctx.RefreshTable()
		return nil
	})
	req := inlineSelectRequest("published")
	req.Header.Set("HX-Current-URL", "http://localhost/events?events_search=live&events_filter%5BRegion%5D=west")
	recorder := httptest.NewRecorder()

	column.HandleInlineUpdate(recorder, req, driver)

	if tableRequest.Search != "live" || len(tableRequest.Filters) != 1 || tableRequest.Filters[0].Name != "Region" {
		t.Fatalf("expected current table request in inline edit context, got %#v", tableRequest)
	}
	if !strings.Contains(recorder.Header().Get("HX-Trigger"), "refresh-table") {
		t.Fatalf("expected RefreshTable to append the table refresh trigger, got %q", recorder.Header().Get("HX-Trigger"))
	}
}

func TestSelectColumnCellRendersTargetedUpdateAttributes(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	selectColumn, modelDriver := newInlineSelectColumn(t, &data)
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	recorder := httptest.NewRecorder()
	columnCtx := ctxdriver.NewColumnContext(req, recorder, request.TableRequest{})
	columnCtx.TableFEID = "events"
	columnCtx.TableInlineUpdateRoute = "/events/table/inline/{column}/{id}"
	concrete := selectColumn.Resolve(columnCtx)
	instance := concrete.Resolve(&ctxdriver.TableCell[inlineSelectModel]{
		Column: columnCtx,
		Model:  &data[0],
		Value:  data[0].Status,
		Driver: modelDriver,
	})

	var rendered bytes.Buffer
	if err := instance.Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render select column: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, "<td") {
		t.Fatalf("expected select column to render inside a table cell, got %s", html)
	}
	if !strings.Contains(html, `hx-post="/events/table/inline/Status/1?feid=events"`) {
		t.Fatalf("expected targeted inline update route, got %s", html)
	}
	if !strings.Contains(html, `id="events-Status-1"`) {
		t.Fatalf("expected row-specific select ID, got %s", html)
	}
}

func TestSelectColumnCellDisablesUnauthorizedUpdates(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	selectColumn, modelDriver := newInlineSelectColumn(t, &data)
	selectColumn.AuthorizeUsing(func(_ *ctxtable.InlineEdit[inlineSelectModel]) bool { return false })
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	recorder := httptest.NewRecorder()
	columnCtx := ctxdriver.NewColumnContext(req, recorder, request.TableRequest{})
	columnCtx.TableFEID = "events"
	columnCtx.TableInlineUpdateRoute = "/events/table/inline/{column}/{id}"
	instance := selectColumn.Resolve(columnCtx).Resolve(&ctxdriver.TableCell[inlineSelectModel]{
		Column: columnCtx,
		Model:  &data[0],
		Value:  data[0].Status,
		Driver: modelDriver,
	})

	var rendered bytes.Buffer
	if err := instance.Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render unauthorized select column: %v", err)
	}
	html := rendered.String()
	// The trigger is a role="button" element, so it is disabled through ARIA
	// and the component config rather than the native attribute.
	if !strings.Contains(html, `aria-disabled="true"`) || !strings.Contains(html, `&#34;disabled&#34;:true`) {
		t.Fatalf("expected unauthorized select column to be disabled, got %s", html)
	}
	if strings.Contains(html, "hx-post=") {
		t.Fatalf("expected unauthorized select column to omit update attributes, got %s", html)
	}
	if strings.Contains(html, "data-no-morph") {
		t.Fatalf("expected inline select authorization state to refresh during table morphs, got %s", html)
	}
}

func TestSelectColumnAuthorizationReceivesResolvedListTableRequest(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	selectColumn, modelDriver := newInlineSelectColumn(t, &data)
	var authorizedWith request.TableRequest
	selectColumn.AuthorizeUsing(func(ctx *ctxtable.InlineEdit[inlineSelectModel]) bool {
		authorizedWith = ctx.TableRequest
		return true
	})
	req := httptest.NewRequest(http.MethodGet, "/events?events_filter%5BRegion%5D=west", nil)
	recorder := httptest.NewRecorder()
	tableRequest := request.NewTableRequestForTable(req, "events")
	columnCtx := ctxdriver.NewColumnContext(req, recorder, tableRequest)
	columnCtx.TableFEID = "events"
	columnCtx.TableInlineUpdateRoute = "/events/table/inline/{column}/{id}"
	selectColumn.Resolve(columnCtx).Resolve(&ctxdriver.TableCell[inlineSelectModel]{
		Column: columnCtx,
		Model:  &data[0],
		Value:  data[0].Status,
		Driver: modelDriver,
	})

	if len(authorizedWith.Filters) != 1 || authorizedWith.Filters[0].Name != "Region" || authorizedWith.Filters[0].Get() != "west" {
		t.Fatalf("expected resolved list filters in authorization context, got %#v", authorizedWith)
	}
}

func TestSelectColumnCanReuseFormSelectConfiguration(t *testing.T) {
	shared := fields.NewSelect[inlineSelectModel]("Status").
		Options([]collections.Pair[string, string]{{Key: "draft", Value: "Draft"}}).
		Required()
	column := columns.NewSelect[inlineSelectModel]("Status").
		Field(shared)

	if column.SelectField == shared {
		t.Fatal("expected the table column to copy the shared form field")
	}
	if len(column.SelectField.ValidationRulesArr) != len(shared.ValidationRulesArr) {
		t.Fatal("expected shared form validation rules to be retained")
	}
	if !column.SelectField.RequiredBool.Get(nil) {
		t.Fatal("expected shared required state to be retained")
	}
}

func TestSelectColumnSearchBuildersRemainDistinct(t *testing.T) {
	column := columns.NewSelect[inlineSelectModel]("Status").
		SelectSearchable().
		Searchable()

	if !column.SelectField.SearchableBool.Get(nil) {
		t.Fatal("expected SelectSearchable to enable dropdown searching")
	}
	if !column.SearchableBool.Get(nil) {
		t.Fatal("expected Searchable to enable table searching")
	}
}
