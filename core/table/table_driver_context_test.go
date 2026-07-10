package table

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/request"
)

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
		DriverFn(func(ctx *ctxDriver.TableResolve) driver.IDriver[tableDriverContextModel] {
			seen = ctx.TableRequest
			seenRequest = true
			return modelDriver
		})
	tableResolvable := NewResolvableTable("/events", definition)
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

func TestTableRequiresDriverAtResolve(t *testing.T) {
	definition := NewTable[tableDriverContextModel](nil).FEID("events")
	tableResolvable := NewResolvableTable("/events", definition)
	req := httptest.NewRequest("GET", "/events", nil)

	_, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance[tableDriverContextModel], *ctxDriver.Column](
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
		DriverFn(func(ctx *ctxDriver.TableResolve) driver.IDriver[tableDriverContextModel] {
			return modelDriver
		})
	tableResolvable := NewResolvableTable("/events", definition)
	req := httptest.NewRequest("GET", "/events", nil)

	_, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance[tableDriverContextModel], *ctxDriver.Column](
		httptest.NewRecorder(),
		req,
		resolvers.TableResolverList,
		tableResolvable,
	)
	if err != nil {
		t.Fatalf("expected DriverFn table driver to resolve, got %v", err)
	}
}

type tableDriverContextTestDriver struct{}

func (tableDriverContextTestDriver) GetName() string { return "test" }

func (tableDriverContextTestDriver) ListQuery(_ []driver.IDriverColumn[tableDriverContextModel], _ []driver.IDriverFilter[tableDriverContextModel], ctx *ctxDriver.Column) (*driver.ListQueryResult[tableDriverContextModel], error) {
	return &driver.ListQueryResult[tableDriverContextModel]{
		Rows:  []driver.ListQueryResultRow[tableDriverContextModel]{{ID: "1", Model: tableDriverContextModel{ID: 1, Name: "Alpha"}}},
		Count: 1,
		Page:  int64(ctx.TableRequest.Page),
		Limit: ctx.TableRequest.PerPage,
	}, nil
}

func (tableDriverContextTestDriver) FindByID(string, ...string) (*tableDriverContextModel, error) {
	return &tableDriverContextModel{ID: 1, Name: "Alpha"}, nil
}

func (tableDriverContextTestDriver) Create(v ...*tableDriverContextModel) ([]*tableDriverContextModel, error) {
	return v, nil
}

func (tableDriverContextTestDriver) Update(v ...*tableDriverContextModel) ([]*tableDriverContextModel, error) {
	return v, nil
}

func (tableDriverContextTestDriver) Upsert(v ...*tableDriverContextModel) ([]*tableDriverContextModel, error) {
	return v, nil
}

func (tableDriverContextTestDriver) Delete(...*tableDriverContextModel) error { return nil }

func (tableDriverContextTestDriver) SupportsFiltering() bool { return false }

func (tableDriverContextTestDriver) SupportsSearching() bool { return false }

func (tableDriverContextTestDriver) SupportsSorting() bool { return false }
