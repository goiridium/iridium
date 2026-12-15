package table

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/internal/registry"
)

// A row's click URL is rendered into hx-get, and htmx runs a js: or
// javascript: request URL as script, so a ClickURLFn that returns a value
// from the record must not hand one through.
func TestRowClickURLRefusesAScriptURL(t *testing.T) {
	rows := []tableDriverContextModel{
		{ID: 1, Name: "/orders/1"},
		{ID: 2, Name: "javascript:alert(document.domain)"},
		{ID: 3, Name: " JS:alert(1)"},
		{ID: 4, Name: "https://example.test/orders/4"},
	}
	definition := New[tableDriverContextModel](slicedriver.New(&rows, nil)).
		ID("orders").
		ClickURLFn(func(ctx *ctxdriver.TableRow[tableDriverContextModel]) (string, error) { return ctx.Model.Name, nil })

	instance, err := registry.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxdriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/orders", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/orders", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	want := map[string]string{
		"1": "/orders/1",
		"2": "",
		"3": "",
		"4": "https://example.test/orders/4",
	}
	if len(instance.TableRowInstances) != len(want) {
		t.Fatalf("resolved %d rows, want %d", len(instance.TableRowInstances), len(want))
	}
	for _, row := range instance.TableRowInstances {
		if row.ClickURL != want[row.ID] {
			t.Errorf("row %s click URL = %q, want %q", row.ID, row.ClickURL, want[row.ID])
		}
	}
}
