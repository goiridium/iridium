package table

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/driver"
	columnComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/internal/registry"
)

type queryRecordingDriver struct {
	tableDriverContextTestDriver
	query *driver.Query
}

func (d queryRecordingDriver) Query(ctx context.Context, q driver.Query) (*driver.Page[tableDriverContextModel], error) {
	*d.query = q
	return d.tableDriverContextTestDriver.Query(ctx, q)
}

// A column's relationship had no setter: a column whose key isn't a path
// through the relation (a CustomColumn showing the relation's fields from its
// StateFn) couldn't ask the driver to load it. Relationship(name) reaches the
// driver's query.
func TestAColumnCanNameTheRelationItReads(t *testing.T) {
	var query driver.Query
	recording := queryRecordingDriver{query: &query}
	definition := New[tableDriverContextModel](recording).ID("events").Columns(
		columnComponents.NewTextColumnResolvable[tableDriverContextModel]("Name"),
		columnComponents.NewCustomColumnResolvable[tableDriverContextModel]("Owner").Relationship("Owner"),
	)
	if _, err := registry.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxDriver.Column](
		httptest.NewRecorder(), httptest.NewRequest("GET", "/events", nil), resolvers.TableResolverList, NewTableResolvable("/events", definition),
	); err != nil {
		t.Fatal(err)
	}
	for _, field := range query.Fields {
		if field.Name == "Owner" {
			if field.Relationship != "Owner" {
				t.Fatalf("the Owner column asks the driver for relationship %q, want Owner", field.Relationship)
			}
			return
		}
	}
	t.Fatalf("the query has no Owner field: %+v", query.Fields)
}
