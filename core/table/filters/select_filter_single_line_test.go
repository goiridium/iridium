package filters_test

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

func TestSelectFilterSingleLine(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	singleLine := func(f *filters.SelectFilterResolvable[FilterModel]) bool {
		return f.Resolve(ctx).(*filters.SelectFilterConcrete[FilterModel]).IsSingleLine()
	}

	if singleLine(filters.NewSelectFilterResolvable[FilterModel]("Status").Multiple()) {
		t.Error("a select filter keeps its badges on one line by default")
	}
	if !singleLine(filters.NewSelectFilterResolvable[FilterModel]("Status").Multiple().SingleLine()) {
		t.Error("SingleLine() didn't reach the filter")
	}
	if !singleLine(filters.NewSelectFilterResolvable[FilterModel]("Status").Multiple().
		SingleLineFn(func(*ctxDriver.Column) bool { return true })) {
		t.Error("SingleLineFn() didn't reach the filter")
	}
}
