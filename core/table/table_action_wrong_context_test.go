package table_test

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
)

// A page's HeaderActions take any action of the model, so a table's header
// action compiles there; rendering it then asserted the page's context to the
// table's with no check: "interface conversion" panicked the page. It now
// names the mismatch (an assert in development) and leaves the action out.
func TestAnActionRenderedWithTheWrongContextIsLeftOut(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })
	export := tableAction.NewHeaderActionResolvable[renderedTableModel]("export").
		Callback(func(*ctxTable.Table[renderedTableModel]) error { return nil })
	page := &ctxPanel.PanelPage{Context: context.NewContext(httptest.NewRequest("GET", "/orders", nil), httptest.NewRecorder())}
	resolve := func() (recovered any, resolvedNil bool) {
		defer func() { recovered = recover() }()
		return nil, export.Resolve(page) == nil
	}

	config.Config.EnableInternalAsserts = false
	if recovered, resolvedNil := resolve(); recovered != nil || !resolvedNil {
		t.Fatalf("in production: panic %v, left out %v; want the action left out", recovered, resolvedNil)
	}
	config.Config.EnableInternalAsserts = true
	if recovered, _ := resolve(); recovered == nil || !strings.Contains(fmt.Sprint(recovered), "built for a *ctxTable.Table") {
		t.Fatalf("in development: %v; want the assert naming both contexts", recovered)
	}
}
