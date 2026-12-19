package filters_test

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

// Two tables on one page often share a filter, and a select finds its label by
// the filter's id, so a click on one table's label reached the other table's
// select. A filter's id includes its table's.
func TestAFilterIsNamedWithinItsTable(t *testing.T) {
	region := filters.NewFilterFieldResolvable("Region")
	id := func(tableFEID string) string {
		ctx := ctxdriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
		ctx.TableFEID = tableFEID
		return region.Resolve(ctx).GetID()
	}
	if east, west := id("east"), id("west"); east == west {
		t.Fatalf("two tables' Region filters share the id %q", east)
	}
	if got := id(""); got != "filter-Region" {
		t.Errorf("outside a table the filter's id is %q, want filter-Region", got)
	}

	custom := filters.NewFilterFieldResolvable("Region")
	custom.ID = "where"
	ctx := ctxdriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	ctx.TableFEID = "east"
	if got := custom.Resolve(ctx).GetID(); got != "where" {
		t.Errorf("a filter given its own id has %q, want where", got)
	}
}
