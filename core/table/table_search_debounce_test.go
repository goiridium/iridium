package table

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	irconfig "github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

// A table copied the app's InputDebounceMs for its search when it was built,
// usually before NewIridiumApp(cfg) sets it, so its search kept the default
// 500ms. The configured value is read when the table resolves; the table's
// own SearchDebounceMs wins.
func TestTableSearchReadsTheConfiguredDebounceWhenItResolves(t *testing.T) {
	plain := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).FEID("events")
	own := NewTable[tableDriverContextModel](tableDriverContextTestDriver{}).FEID("events").SearchDebounceMs(250)
	previous := irconfig.Config.InputDebounceMs
	irconfig.Config.InputDebounceMs = 100
	t.Cleanup(func() { irconfig.Config.InputDebounceMs = previous })

	for name, tc := range map[string]struct {
		definition *TableDefinition[tableDriverContextModel]
		want       int
	}{"built before the config": {plain, 100}, "with its own SearchDebounceMs": {own, 250}} {
		instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance[tableDriverContextModel], *ctxDriver.Column](
			httptest.NewRecorder(), httptest.NewRequest("GET", "/events", nil), resolvers.TableResolverList, NewTableResolvable("/events", tc.definition),
		)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if instance.SearchDebounceMs != tc.want {
			t.Errorf("%s: search debounce %dms, want %dms", name, instance.SearchDebounceMs, tc.want)
		}
	}
}
