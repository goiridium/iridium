package filters_test

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

// A text filter's clear button is on by default, and Clearable() could only
// turn it on. Clearable(false) removes it.
func TestATextFiltersClearButtonCanBeTurnedOff(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	resolve := func(f *filters.TextFilterResolvable[FilterModel]) bool {
		return f.Resolve(ctx).(*filters.TextFilterConcrete[FilterModel]).IsClearable()
	}
	if !resolve(filters.NewTextFilterResolvable[FilterModel]("Name")) {
		t.Error("a text filter has no clear button by default")
	}
	if resolve(filters.NewTextFilterResolvable[FilterModel]("Name").Clearable(false)) {
		t.Error("Clearable(false) kept the clear button")
	}
	if !resolve(filters.NewTextFilterResolvable[FilterModel]("Name").Clearable(false).Clearable()) {
		t.Error("Clearable() didn't turn it back on")
	}
}
