package table

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/internal/registry"
)

type keyedOrder struct {
	ID     string
	Number int
}

// A record whose key is empty, as a uuid key saved before anything filled it
// in, failed the whole table: its row's link to its record page can't be
// built. That row is now shown without a link, and the others keep theirs.
func TestRowWithoutKeyIsShownWithoutLink(t *testing.T) {
	rows := []keyedOrder{{ID: "", Number: 1001}, {ID: "7d3f7a52", Number: 1002}}
	definition := New[keyedOrder](slicedriver.New(&rows, nil)).
		ID("orders").
		ClickRecordPage(tableRecordPageTarget{pattern: "/orders/{id}", recordParam: "id"})
	request := httptest.NewRequest(http.MethodGet, "/orders", nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))

	instance, err := registry.ResolveConcreteWithRequest[*TableResolvable[keyedOrder], *TableInstance, *ctxdriver.Column](
		httptest.NewRecorder(),
		request,
		resolvers.TableResolverList,
		NewTableResolvable("/orders", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	links := map[int]string{}
	for _, row := range instance.TableRowInstances {
		links[row.Model.(keyedOrder).Number] = row.ClickURL
	}
	if len(links) != 2 || links[1001] != "" || links[1002] != "/admin/orders/7d3f7a52" {
		t.Fatalf("row links = %v, want both rows, the one without a key unlinked", links)
	}
}
