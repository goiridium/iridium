package table

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/routes"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/network/request"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type tableRecordPageTarget struct {
	pattern     string
	recordParam string
}

func (p tableRecordPageTarget) URL(r *http.Request, values ...routes.Value) (string, error) {
	return routes.Resolve(p.pattern, r, values...)
}

func (p tableRecordPageTarget) GetRecordParam() string {
	return p.recordParam
}

type tableDriverContextModel struct {
	ID   uint
	Name string
}

func TestTableDriverFnReceivesCurrentTableRequest(t *testing.T) {
	modelDriver := tableDriverContextTestDriver{}
	var seen request.TableRequest
	seenRequest := false

	definition := NewTable[tableDriverContextModel](modelDriver).
		FEID("events").
		DriverFn(func(ctx *ctxDriver.TableResolve) (driver.IDriver[tableDriverContextModel], error) {
			seen = ctx.TableRequest
			seenRequest = true
			return modelDriver, nil
		})
	tableResolvable := NewTableResolvable("/events", definition)
	req := httptest.NewRequest("GET", "/events?events_search=alpha&events_filter%5Bstatus%5D=unvalidated", nil)

	_ = tableResolvable.ResolveRaw(httptest.NewRecorder(), req)

	if !seenRequest {
		t.Fatal("expected table DriverFn to receive the current TableRequest")
	}
	if seen.Search != "alpha" {
		t.Fatalf("expected namespaced search to be parsed, got %q", seen.Search)
	}
	if len(seen.Filters) != 1 || seen.Filters[0].Name != "status" || seen.Filters[0].Get() != "unvalidated" {
		t.Fatalf("expected raw filter request value, got %#v", seen.Filters)
	}
}

// A DriverFn that loads data by a filter's value (one day of a log) must see
// the filter's default on the first load, as the filter control does.
func TestTableDriverFnSeesFilterDefaultsOnFirstLoad(t *testing.T) {
	modelDriver := tableDriverContextTestDriver{}
	var seen []string
	definition := NewTable[tableDriverContextModel](nil).
		FEID("audit").
		Filters(filter.NewTimeFilterResolvable[tableDriverContextModel]("Date").DefaultValue("2026-07-11")).
		DriverFn(func(ctx *ctxDriver.TableResolve) (driver.IDriver[tableDriverContextModel], error) {
			value, _ := ctx.TableRequest.FilterValue("Date")
			seen = append(seen, value)
			return modelDriver, nil
		})
	resolvable := NewTableResolvable("/audit", definition)

	_ = resolvable.ResolveRaw(httptest.NewRecorder(), httptest.NewRequest("GET", "/audit", nil))
	if len(seen) != 1 || seen[0] != "2026-07-11" {
		t.Fatalf("DriverFn saw date %q on the first load, want the filter default", seen)
	}

	seen = nil
	_ = resolvable.ResolveRaw(httptest.NewRecorder(), httptest.NewRequest("GET", "/audit?audit_filter%5BDate%5D=2026-07-09", nil))
	if len(seen) != 1 || seen[0] != "2026-07-09" {
		t.Fatalf("DriverFn saw date %q, want the requested day", seen)
	}
}

func TestTableRequiresDriverAtResolve(t *testing.T) {
	definition := NewTable[tableDriverContextModel](nil).FEID("events")
	tableResolvable := NewTableResolvable("/events", definition)
	req := httptest.NewRequest("GET", "/events", nil)

	_, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		req,
		resolvers.TableResolverList,
		tableResolvable,
	)
	if err == nil {
		t.Fatal("expected missing table driver to fail resolution")
	}
	if !strings.Contains(err.Error(), "table requires a driver") {
		t.Fatalf("expected missing driver error, got %v", err)
	}
}

func TestTableAllowsDriverFnAtResolve(t *testing.T) {
	modelDriver := tableDriverContextTestDriver{}
	definition := NewTable[tableDriverContextModel](nil).
		FEID("events").
		DriverFn(func(ctx *ctxDriver.TableResolve) (driver.IDriver[tableDriverContextModel], error) {
			return modelDriver, nil
		})
	tableResolvable := NewTableResolvable("/events", definition)
	req := httptest.NewRequest("GET", "/events", nil)

	_, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		req,
		resolvers.TableResolverList,
		tableResolvable,
	)
	if err != nil {
		t.Fatalf("expected DriverFn table driver to resolve, got %v", err)
	}
}

func TestTableMultiSortReachesResolvedInstance(t *testing.T) {
	definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).
		FEID("events").
		MultiSort(false)

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", "/events", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	if instance.MultiSort {
		t.Fatal("expected single-sort configuration to reach the resolved instance")
	}
}

func TestTableActiveSortingLabelsAreEnabledByDefault(t *testing.T) {
	definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).FEID("events")

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", "/events", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	if !instance.ShowSortLabels {
		t.Fatal("expected active sort labels to be enabled by default")
	}
}

func TestTableActiveSortingLabelsCanBeDisabled(t *testing.T) {
	definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).
		FEID("events").
		ActiveSortingLabels(false)

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", "/events", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	if instance.ShowSortLabels {
		t.Fatal("expected active sort labels to be disabled explicitly")
	}
}

func TestClickRecordPageResolvesAncestorsAndRowRecordParameter(t *testing.T) {
	target := tableRecordPageTarget{
		pattern:     "/campuses/{campus}/buildings/{building}/rooms/{room}/edit",
		recordParam: "room",
	}
	definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).
		FEID("rooms").
		ClickRecordPage(target)
	resolvable := NewTableResolvable("/campuses/{campus}/buildings/{building}/rooms", definition)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	request.SetPathValue("campus", "2")
	request.SetPathValue("building", "8")

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		request,
		resolvers.TableResolverList,
		resolvable,
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	if got, want := instance.TableRowInstances[0].ClickURL, "/admin/campuses/2/buildings/8/rooms/1/edit"; got != want {
		t.Fatalf("click URL = %q, want %q", got, want)
	}
}

func TestDoubleClickCallbackUsesItsOwnRowAction(t *testing.T) {
	definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).
		FEID("events").
		ClickToSelect().
		DoubleClick(func(*ctxTable.TableRowAction[tableDriverContextModel]) error { return nil })

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", "/events", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}

	if !instance.ClickToSelect || !instance.TableRowInstances[0].ClickToSelect {
		t.Fatal("expected click-to-select mode to reach the resolved table and row")
	}
	attrs := instance.TableRowInstances[0].DoubleClickAttributes
	postPath, ok := attrs[":hx-post"].(string)
	if !ok || !strings.Contains(postPath, "row-double-click") {
		t.Fatalf("expected the double-click action route, got %#v", attrs)
	}
}

func TestDoubleClickCallbackCanBeCombinedWithClick(t *testing.T) {
	definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).
		FEID("events").
		Click(func(*ctxTable.TableRowAction[tableDriverContextModel]) error { return nil }).
		DoubleClick(func(*ctxTable.TableRowAction[tableDriverContextModel]) error { return nil })

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", "/events", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}

	row := instance.TableRowInstances[0]
	clickPath, ok := row.RowClickAttributes[":hx-post"].(string)
	if !ok || !strings.Contains(clickPath, "row-click") {
		t.Fatalf("expected the single-click action route, got %#v", row.RowClickAttributes)
	}
	doubleClickPath, ok := row.DoubleClickAttributes[":hx-post"].(string)
	if !ok || !strings.Contains(doubleClickPath, "row-double-click") {
		t.Fatalf("expected the double-click action route, got %#v", row.DoubleClickAttributes)
	}
}

func TestDoubleClickModalFormCanBeCombinedWithClickToSelect(t *testing.T) {
	modalForm := form.NewForm[tableDriverContextModel](tableDriverContextTestDriver{})
	definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).
		FEID("events").
		ClickToSelect().
		DoubleClickModalForm(modalForm)

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", "/events", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}

	row := instance.TableRowInstances[0]
	if !row.ClickToSelect || !row.HasDoubleClickAction() {
		t.Fatalf("expected click-to-select and double-click modal behaviour, got %#v", row)
	}
	if got, want := row.DoubleClickAttributes["hx-target"], "#modal-content"; got != want {
		t.Fatalf("double-click modal target = %#v, want %q", got, want)
	}
	if got, ok := row.DoubleClickAttributes["hx-get"].(string); !ok || !strings.HasSuffix(got, "/modal/form") {
		t.Fatalf("expected double-click modal form URL, got %#v", row.DoubleClickAttributes)
	}
}

func TestDoubleClickHiddenFnLeavesRowsWithoutTheDoubleClick(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		var seen *tableDriverContextModel
		definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).
			FEID("events").
			ClickToSelect().
			DoubleClickModalForm(form.NewForm[tableDriverContextModel](tableDriverContextTestDriver{})).
			DoubleClickHiddenFn(func(ctx *ctxTable.TableRowAction[tableDriverContextModel]) bool {
				seen = ctx.Model
				return hidden
			})

		instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
			httptest.NewRecorder(),
			httptest.NewRequest("GET", "/events", nil),
			resolvers.TableResolverList,
			NewTableResolvable("/events", definition),
		)
		if err != nil {
			t.Fatalf("resolve table: %v", err)
		}

		row := instance.TableRowInstances[0]
		if row.HasDoubleClickAction() == hidden {
			t.Errorf("hidden=%v: row double-click = %#v", hidden, row.DoubleClickAttributes)
		}
		if !row.ClickToSelect {
			t.Errorf("hidden=%v: row lost click-to-select", hidden)
		}
		if seen == nil || seen.ID != 1 {
			t.Errorf("hidden=%v: fn saw model %#v, want the row's", hidden, seen)
		}
	}
}

func TestClickHiddenFnLeavesRowsWithoutTheClick(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		var seen *tableDriverContextModel
		definition := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).
			FEID("events").
			Click(func(*ctxTable.TableRowAction[tableDriverContextModel]) error { return nil }).
			ClickHiddenFn(func(ctx *ctxTable.TableRowAction[tableDriverContextModel]) bool {
				seen = ctx.Model
				return hidden
			}).
			DoubleClick(func(*ctxTable.TableRowAction[tableDriverContextModel]) error { return nil })

		instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
			httptest.NewRecorder(),
			httptest.NewRequest("GET", "/events", nil),
			resolvers.TableResolverList,
			NewTableResolvable("/events", definition),
		)
		if err != nil {
			t.Fatalf("resolve table: %v", err)
		}

		row := instance.TableRowInstances[0]
		if row.HasRowClickAction() == hidden {
			t.Errorf("hidden=%v: row click = %#v", hidden, row.RowClickAttributes)
		}
		if !row.HasDoubleClickAction() {
			t.Errorf("hidden=%v: row lost its double-click", hidden)
		}
		if seen == nil || seen.ID != 1 {
			t.Errorf("hidden=%v: fn saw model %#v, want the row's", hidden, seen)
		}
	}
}

func TestTableHotSwapsConfiguredDriverTypes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:table-hot-swap?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&tableDriverContextModel{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]tableDriverContextModel{
		{ID: 1, Name: "Gorm match"},
		{ID: 2, Name: "Gorm ignored"},
	}).Error; err != nil {
		t.Fatal(err)
	}

	gormSource := gormdriver.NewGormDriver[tableDriverContextModel](db).
		WithSearch("Name", func(query *gorm.DB, search driver.Search) *gorm.DB {
			return query.Where("name = ?", "Gorm "+search.Value)
		})

	sliceModels := []tableDriverContextModel{
		{ID: 3, Name: "Slice match"},
		{ID: 4, Name: "Slice ignored"},
	}
	sliceSource := slicedriver.NewSliceDriver(&sliceModels, nil).
		WithSearch("Name", func(model *tableDriverContextModel, search driver.Search) bool {
			return model.Name == "Slice "+search.Value
		})

	definition := NewTable[tableDriverContextModel](nil).
		FEID("events").
		Columns(tableComponents.NewTextColumnResolvable[tableDriverContextModel]("Name").Searchable()).
		DriverFn(func(ctx *ctxDriver.TableResolve) (driver.IDriver[tableDriverContextModel], error) {
			if ctx.Request.URL.Query().Get("backend") == "gorm" {
				return gormSource, nil
			}
			return sliceSource, nil
		})
	resolvable := NewTableResolvable("/events", definition)

	resolve := func(backend string) *TableInstance {
		t.Helper()
		req := httptest.NewRequest("GET", "/events?backend="+backend+"&events_search=match", nil)
		instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
			httptest.NewRecorder(),
			req,
			resolvers.TableResolverList,
			resolvable,
		)
		if err != nil {
			t.Fatalf("resolve %s source: %v", backend, err)
		}
		return instance
	}

	gormTable := resolve("gorm")
	sliceTable := resolve("slice")
	if got := gormTable.TableRowInstances; len(got) != 1 || got[0].Model.(tableDriverContextModel).Name != "Gorm match" {
		t.Fatalf("unexpected GORM rows: %#v", got)
	}
	if got := sliceTable.TableRowInstances; len(got) != 1 || got[0].Model.(tableDriverContextModel).Name != "Slice match" {
		t.Fatalf("unexpected slice rows: %#v", got)
	}
}

type tableDriverContextTestDriver struct{}

func (tableDriverContextTestDriver) Query(context.Context, driver.Query) (*driver.Page[tableDriverContextModel], error) {
	return &driver.Page[tableDriverContextModel]{
		Models: []tableDriverContextModel{{ID: 1, Name: "Alpha"}},
		Total:  1,
	}, nil
}

func (tableDriverContextTestDriver) FindByID(context.Context, string, ...string) (*tableDriverContextModel, error) {
	return &tableDriverContextModel{ID: 1, Name: "Alpha"}, nil
}

func (tableDriverContextTestDriver) Create(_ context.Context, v ...*tableDriverContextModel) ([]*tableDriverContextModel, error) {
	return v, nil
}

func (tableDriverContextTestDriver) Update(_ context.Context, v ...*tableDriverContextModel) ([]*tableDriverContextModel, error) {
	return v, nil
}

func (tableDriverContextTestDriver) Upsert(_ context.Context, v ...*tableDriverContextModel) ([]*tableDriverContextModel, error) {
	return v, nil
}

func (tableDriverContextTestDriver) Delete(context.Context, ...*tableDriverContextModel) error {
	return nil
}
