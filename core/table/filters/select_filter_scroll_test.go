package filters_test

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

// A select filter's NoScroll() reached its concrete but the popover always
// scrolled. Scrolling is the default, and NoScroll turns it off.
func TestSelectFilterScrollsUnlessNoScroll(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	if !filters.NewSelectFilterResolvable[FilterModel]("Status").Resolve(ctx).(*filters.SelectFilterConcrete[FilterModel]).IsScrollable() {
		t.Error("a select filter doesn't scroll by default")
	}
	if filters.NewSelectFilterResolvable[FilterModel]("Status").NoScroll().Resolve(ctx).(*filters.SelectFilterConcrete[FilterModel]).IsScrollable() {
		t.Error("NoScroll() still scrolls")
	}
}
