package filters_test

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

// A tab filter had no Disabled or Attributes, and its Label only named its
// chip. They reach its concrete, which shows a label only when one was set.
func TestTabFilterTakesLabelDisabledAndAttributes(t *testing.T) {
	ctx := ctxdriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	tabs := []collections.Pair[string, string]{{Key: "active", Value: "Active"}}
	resolve := func(f *filters.TabFilterResolvable[FilterModel]) *filters.TabFilterConcrete[FilterModel] {
		return f.Resolve(ctx).(*filters.TabFilterConcrete[FilterModel])
	}
	if plain := resolve(filters.NewTab[FilterModel]("status").Tabs(tabs)); plain.GetShownLabel() != "" || plain.GetLabel() != "Status" {
		t.Errorf("default label: shown %q, chip %q", plain.GetShownLabel(), plain.GetLabel())
	}
	set := resolve(filters.NewTab[FilterModel]("status").Tabs(tabs).
		Label("Order status").Disabled().Attributes(map[string]any{"data-probe": "1"}))
	if set.GetShownLabel() != "Order status" || !set.IsDisabled() || set.GetAttributes()["data-probe"] != "1" {
		t.Errorf("label %q, disabled %t, attributes %v", set.GetShownLabel(), set.IsDisabled(), set.GetAttributes())
	}
	if empty := resolve(filters.NewTab[FilterModel]("status").Tabs(tabs).Label("")); empty.GetShownLabel() != "" || empty.GetLabel() != "Status" {
		t.Errorf("empty label: shown %q, chip %q", empty.GetShownLabel(), empty.GetLabel())
	}
}

// A filter without a label showed its name as the code has it: "PublishedAt".
func TestAFilterLabelThatIsNotSetIsTheNameInWords(t *testing.T) {
	ctx := ctxdriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	for name, want := range map[string]string{"PublishedAt": "Published at", "CategoryID": "Category ID", "Address.City": "City"} {
		if got := filters.NewTextFilterConcrete[FilterModel](name).GetLabel(); got != want {
			t.Errorf("NewTextFilterConcrete(%q) is labelled %q, want %q", name, got, want)
		}
		if got := filters.NewFilterFieldResolvable(name).Resolve(ctx).GetLabel(); got != want {
			t.Errorf("a resolved filter named %q is labelled %q, want %q", name, got, want)
		}
	}
}
