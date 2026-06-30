package components_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	fieldComponents "github.com/iridiumgo/iridium/core/field/components"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/network/request"
)

func TestMain(m *testing.M) {
	defaults.RegisterDefaultViews()
	os.Exit(m.Run())
}

type inlineSelectModel struct {
	ID     uint
	Status string
}

func newInlineSelectColumn(t *testing.T, data *[]inlineSelectModel) (*tableComponents.SelectColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]], *slicedriver.SliceDriver[inlineSelectModel]) {
	t.Helper()
	batch.RegisterUserType[inlineSelectModel]()
	driver := slicedriver.NewSliceDriver(data, &sync.RWMutex{})
	column := tableComponents.NewSelectColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
		Options([]collections.Pair[string, string]{
			{Key: "draft", Value: "Draft"},
			{Key: "published", Value: "Published"},
		}).
		Required().
		AuthorizeUsing(func(_ *ctxTable.InlineEdit[inlineSelectModel]) bool { return true }).
		UpdateUsing(func(state string, ctx *ctxTable.InlineEdit[inlineSelectModel]) error {
			ctx.Model.Status = state
			_, err := ctx.Driver.Update(ctx.Model)
			return err
		})
	return column, driver
}

func inlineSelectRequest(value string) *http.Request {
	form := url.Values{"Status": []string{value}}
	req := httptest.NewRequest(http.MethodPost, "/events/table/inline/Status/1?feid=events", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("column", "Status")
	req.SetPathValue("id", "1")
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
	batch.RegisterUserType[inlineSelectModel]()
	driver := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})
	column := tableComponents.NewSelectColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
		Options([]collections.Pair[string, string]{{Key: "draft", Value: "Draft"}}).
		Nullable().
		AuthorizeUsing(func(_ *ctxTable.InlineEdit[inlineSelectModel]) bool { return true }).
		UpdateUsing(func(state string, ctx *ctxTable.InlineEdit[inlineSelectModel]) error {
			ctx.Model.Status = state
			_, err := ctx.Driver.Update(ctx.Model)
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
	column.AuthorizeUsing(func(_ *ctxTable.InlineEdit[inlineSelectModel]) bool { return false })
	recorder := httptest.NewRecorder()

	column.HandleInlineUpdate(recorder, inlineSelectRequest("published"), driver)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", recorder.Code)
	}
	if data[0].Status != "draft" {
		t.Fatalf("unauthorized update changed model status to %q", data[0].Status)
	}
}

func TestSelectColumnInlineUpdateReceivesTableRequestAndCanRefreshTable(t *testing.T) {
	data := []inlineSelectModel{{ID: 1, Status: "draft"}}
	column, driver := newInlineSelectColumn(t, &data)
	var tableRequest request.TableRequest
	column.UpdateUsing(func(_ string, ctx *ctxTable.InlineEdit[inlineSelectModel]) error {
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
	columnCtx := ctxDriver.NewColumnContext(req, recorder, request.TableRequest{})
	columnCtx.TableFeId = "events"
	columnCtx.TableInlineUpdateRoute = "/events/table/inline/{column}/{id}"
	concrete := selectColumn.Resolve(columnCtx)
	instance := concrete.Resolve(&ctxDriver.TableCell[inlineSelectModel]{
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
	selectColumn.AuthorizeUsing(func(_ *ctxTable.InlineEdit[inlineSelectModel]) bool { return false })
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	recorder := httptest.NewRecorder()
	columnCtx := ctxDriver.NewColumnContext(req, recorder, request.TableRequest{})
	columnCtx.TableFeId = "events"
	columnCtx.TableInlineUpdateRoute = "/events/table/inline/{column}/{id}"
	instance := selectColumn.Resolve(columnCtx).Resolve(&ctxDriver.TableCell[inlineSelectModel]{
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
	if !strings.Contains(html, " disabled") {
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
	selectColumn.AuthorizeUsing(func(ctx *ctxTable.InlineEdit[inlineSelectModel]) bool {
		authorizedWith = ctx.TableRequest
		return true
	})
	req := httptest.NewRequest(http.MethodGet, "/events?events_filter%5BRegion%5D=west", nil)
	recorder := httptest.NewRecorder()
	tableRequest := request.NewTableRequestForTable(req, "events")
	columnCtx := ctxDriver.NewColumnContext(req, recorder, tableRequest)
	columnCtx.TableFeId = "events"
	columnCtx.TableInlineUpdateRoute = "/events/table/inline/{column}/{id}"
	selectColumn.Resolve(columnCtx).Resolve(&ctxDriver.TableCell[inlineSelectModel]{
		Column: columnCtx,
		Model:  &data[0],
		Value:  data[0].Status,
		Driver: modelDriver,
	})

	if len(authorizedWith.Filters) != 1 || authorizedWith.Filters[0].Name != "Region" || authorizedWith.Filters[0].Value != "west" {
		t.Fatalf("expected resolved list filters in authorization context, got %#v", authorizedWith)
	}
}

func TestSelectColumnCanReuseFormSelectConfiguration(t *testing.T) {
	shared := fieldComponents.NewSelectResolvable[inlineSelectModel, string]("Status").
		Options([]collections.Pair[string, string]{{Key: "draft", Value: "Draft"}}).
		Required()
	column := tableComponents.NewSelectColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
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
	column := tableComponents.NewSelectColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
		SelectSearchable().
		Searchable()

	if !column.SelectField.SearchableBool.Get(nil) {
		t.Fatal("expected SelectSearchable to enable dropdown searching")
	}
	if !column.SearchableBool.Get(nil) {
		t.Fatal("expected Searchable to enable table searching")
	}
}
