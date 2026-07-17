package table

import (
	"testing"

	"github.com/iridiumgo/iridium/core/table/filter"
)

func TestHiddenModalFiltersDoNotExposeFilterControls(t *testing.T) {
	hidden := filter.NewTextFilterResolvable[struct{}, any]("internal").
		Hidden().
		Resolve(nil)
	instance := &TableInstance[struct{}]{
		Filters: []filter.ITableFilter[struct{}]{hidden},
	}

	if instance.HasOneModalFilter() {
		t.Fatal("hidden filters must not expose the filter popover")
	}
	if got := instance.HiddenActiveFilterKeys(); len(got) != 1 || got[0] != "internal" {
		t.Fatalf("hidden active-filter keys = %#v, want [internal]", got)
	}
}

func TestVisibleModalFilterStillExposesFilterControls(t *testing.T) {
	visible := filter.NewTextFilterResolvable[struct{}, any]("status").Resolve(nil)
	instance := &TableInstance[struct{}]{
		Filters: []filter.ITableFilter[struct{}]{visible},
	}

	if !instance.HasOneModalFilter() {
		t.Fatal("visible modal filters must expose the filter popover")
	}
	if got := instance.HiddenActiveFilterKeys(); len(got) != 0 {
		t.Fatalf("visible filter unexpectedly hidden from active filters: %#v", got)
	}
}
