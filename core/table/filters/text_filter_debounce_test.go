package filters_test

import (
	"net/http/httptest"
	"testing"
	"time"

	irconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

// A text filter copied the app's InputDebounceMs when it was built, usually
// before NewApp(cfg) sets it, so it kept the default 500ms. The
// configured value is read when the filter renders; its own DebounceMs wins.
func TestTextFilterReadsTheConfiguredDebounceWhenItRenders(t *testing.T) {
	plain := filters.NewTextFilterResolvable[FilterModel]("Name")
	own := filters.NewTextFilterResolvable[FilterModel]("Status").Debounce(250 * time.Millisecond)
	previous := irconfig.Config.InputDebounceMs
	irconfig.Config.InputDebounceMs = 100
	t.Cleanup(func() { irconfig.Config.InputDebounceMs = previous })

	ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	if got := plain.Resolve(ctx).(*filters.TextFilterConcrete[FilterModel]).DebounceMsInt; got != 100 {
		t.Errorf("a text filter built before the config renders with %dms, want the configured 100ms", got)
	}
	if got := own.Resolve(ctx).(*filters.TextFilterConcrete[FilterModel]).DebounceMsInt; got != 250 {
		t.Errorf("DebounceMs(250) renders with %dms", got)
	}
}
