package table

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/registry"
)

// A table copied the app's InputDebounceMs for its search when it was built,
// usually before NewApp(cfg) sets it, so its search kept the default
// 500ms. The configured value is read when the table resolves; the table's
// own SearchDebounceMs wins.
func TestTableSearchReadsTheConfiguredDebounceWhenItResolves(t *testing.T) {
	plain := New[tableDriverContextModel](tableDriverContextTestDriver{}).ID("events")
	own := New[tableDriverContextModel](tableDriverContextTestDriver{}).ID("events").SearchDebounce(250 * time.Millisecond)
	previous := apptest.Config().InputDebounceMs
	apptest.Config().InputDebounceMs = 100
	t.Cleanup(func() { apptest.Config().InputDebounceMs = previous })

	for name, tc := range map[string]struct {
		definition *TableDefinition[tableDriverContextModel]
		want       int
	}{"built before the config": {plain, 100}, "with its own SearchDebounceMs": {own, 250}} {
		instance, err := registry.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxdriver.Column](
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
