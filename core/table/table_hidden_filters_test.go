package table

import (
	"testing"

	"github.com/goiridium/iridium/core/table/filters"
)

func TestHiddenModalFiltersDoNotExposeFilterControls(t *testing.T) {
	hidden := filters.NewTextFilterResolvable[struct{}]("internal").
		Hidden().
		Resolve(nil)
	instance := &TableInstance{
		Filters: []filters.ITableFilterView{hidden},
	}

	if instance.HasOneModalFilter() {
		t.Fatal("hidden filters must not expose the filter popover")
	}
	if got := instance.HiddenActiveFilterKeys(); len(got) != 1 || got[0] != "internal" {
		t.Fatalf("hidden active-filter keys = %#v, want [internal]", got)
	}
}

func TestVisibleModalFilterStillExposesFilterControls(t *testing.T) {
	visible := filters.NewTextFilterResolvable[struct{}]("status").Resolve(nil)
	instance := &TableInstance{
		Filters: []filters.ITableFilterView{visible},
	}

	if !instance.HasOneModalFilter() {
		t.Fatal("visible modal filters must expose the filter popover")
	}
	if got := instance.HiddenActiveFilterKeys(); len(got) != 0 {
		t.Fatalf("visible filter unexpectedly hidden from active filters: %#v", got)
	}
}
