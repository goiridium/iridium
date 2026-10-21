package filter_test

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/network/request"
)

// A tab filter had no Disabled or Attributes, and its Label only named its
// chip. They reach its concrete, which shows a label only when one was set.
func TestTabFilterTakesLabelDisabledAndAttributes(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	tabs := []collections.Pair[string, string]{{Key: "active", Value: "Active"}}
	resolve := func(f *filter.TabFilterResolvable[FilterModel]) *filter.TabFilterConcrete[FilterModel] {
		return f.Resolve(ctx).(*filter.TabFilterConcrete[FilterModel])
	}
	if plain := resolve(filter.NewTabFilterResolvable[FilterModel]("status").Tabs(tabs)); plain.GetShownLabel() != "" || plain.GetLabel() != "status" {
		t.Errorf("default label: shown %q, chip %q", plain.GetShownLabel(), plain.GetLabel())
	}
	set := resolve(filter.NewTabFilterResolvable[FilterModel]("status").Tabs(tabs).
		Label("Order status").Disabled().Attributes(map[string]any{"data-probe": "1"}))
	if set.GetShownLabel() != "Order status" || !set.IsDisabled() || set.GetAttributes()["data-probe"] != "1" {
		t.Errorf("label %q, disabled %t, attributes %v", set.GetShownLabel(), set.IsDisabled(), set.GetAttributes())
	}
	if empty := resolve(filter.NewTabFilterResolvable[FilterModel]("status").Tabs(tabs).Label("")); empty.GetShownLabel() != "" || empty.GetLabel() != "status" {
		t.Errorf("empty label: shown %q, chip %q", empty.GetShownLabel(), empty.GetLabel())
	}
}
