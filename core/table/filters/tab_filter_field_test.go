package filters_test

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

// A tab filter had no Disabled or Attributes, and its Label only named its
// chip. They reach its concrete, which shows a label only when one was set.
func TestTabFilterTakesLabelDisabledAndAttributes(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	tabs := []collections.Pair[string, string]{{Key: "active", Value: "Active"}}
	resolve := func(f *filters.TabFilterResolvable[FilterModel]) *filters.TabFilterConcrete[FilterModel] {
		return f.Resolve(ctx).(*filters.TabFilterConcrete[FilterModel])
	}
	if plain := resolve(filters.NewTabFilterResolvable[FilterModel]("status").Tabs(tabs)); plain.GetShownLabel() != "" || plain.GetLabel() != "status" {
		t.Errorf("default label: shown %q, chip %q", plain.GetShownLabel(), plain.GetLabel())
	}
	set := resolve(filters.NewTabFilterResolvable[FilterModel]("status").Tabs(tabs).
		Label("Order status").Disabled().Attributes(map[string]any{"data-probe": "1"}))
	if set.GetShownLabel() != "Order status" || !set.IsDisabled() || set.GetAttributes()["data-probe"] != "1" {
		t.Errorf("label %q, disabled %t, attributes %v", set.GetShownLabel(), set.IsDisabled(), set.GetAttributes())
	}
	if empty := resolve(filters.NewTabFilterResolvable[FilterModel]("status").Tabs(tabs).Label("")); empty.GetShownLabel() != "" || empty.GetLabel() != "status" {
		t.Errorf("empty label: shown %q, chip %q", empty.GetShownLabel(), empty.GetLabel())
	}
}
