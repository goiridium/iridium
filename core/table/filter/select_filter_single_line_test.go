package filter_test

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/network/request"
)

func TestSelectFilterSingleLine(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	singleLine := func(f *filter.SelectFilterResolvable[FilterModel]) bool {
		return f.Resolve(ctx).(*filter.SelectFilterConcrete[FilterModel]).IsSingleLine()
	}

	if singleLine(filter.NewSelectFilterResolvable[FilterModel]("Status").Multiple()) {
		t.Error("a select filter keeps its badges on one line by default")
	}
	if !singleLine(filter.NewSelectFilterResolvable[FilterModel]("Status").Multiple().SingleLine()) {
		t.Error("SingleLine() didn't reach the filter")
	}
	if !singleLine(filter.NewSelectFilterResolvable[FilterModel]("Status").Multiple().
		SingleLineFn(func(*ctxDriver.Column) bool { return true })) {
		t.Error("SingleLineFn() didn't reach the filter")
	}
}
