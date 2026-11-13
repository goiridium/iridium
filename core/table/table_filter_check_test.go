package table_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
	"github.com/goiridium/iridium/network/wrapper"
)

// A filter naming no field of the model (or a time filter without a query of
// its own) loaded fine until a user applied it; then the table answered a
// generic error and the driver's "register a custom filter with WithFilter"
// reached only the log. A table with a fixed driver now checks its filters when
// its routes are registered, and in development a failed table request answers
// with the cause.
func TestTableFiltersTheDriverCannotApplyAreReported(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = true
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}}

	register := func(definition *table.TableDefinition[renderedTableModel]) (recovered any) {
		defer func() { recovered = recover() }()
		table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(http.NewServeMux()))
		return nil
	}
	bad := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).FEID("events").
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
		Filters(filter.NewTextFilterResolvable[renderedTableModel]("Nope"))
	if recovered := register(bad); recovered == nil || !strings.Contains(fmt.Sprint(recovered), `"Nope" names no exported field`) {
		t.Fatalf("registering a table with an unusable filter: %v; want the driver's message", recovered)
	}
	good := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil).
		WithFilter("Nope", func(*renderedTableModel, driver.Filter) bool { return true })).
		FEID("events").
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
		Filters(filter.NewTextFilterResolvable[renderedTableModel]("Nope"), filter.NewSelectFilterResolvable[renderedTableModel]("Status"))
	if recovered := register(good); recovered != nil {
		t.Fatalf("a filter with its own query and one on a field were refused: %v", recovered)
	}

	// A driver chosen per request can't be checked up front; its failure says why in development.
	previousEnv := config.Config.AppEnv
	t.Cleanup(func() { config.Config.AppEnv = previousEnv })
	dynamic := table.NewTable[renderedTableModel](nil).FEID("events").
		DriverFn(func(*ctxDriver.TableResolve) (driver.IDriver[renderedTableModel], error) {
			return slicedriver.NewSliceDriver(&rows, nil), nil
		}).
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
		Filters(filter.NewTextFilterResolvable[renderedTableModel]("Nope"))
	// The rows route serves infinite scroll's next pages; it answered the
	// generic error even in development.
	for env, want := range map[string]string{"development": "register a custom filter with WithFilter", "production": "Something went wrong"} {
		config.Config.AppEnv, _ = config.ParseEnv(env)
		for _, route := range []string{"/events/table/data?filter[Nope]=x", "/events/table/row?filter[Nope]=x"} {
			response := serveTable(t, dynamic, route)
			if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), want) {
				t.Errorf("%s %s: status %d, body %q; want 500 with %q", env, route, response.Code, response.Body.String(), want)
			}
		}
	}
}
