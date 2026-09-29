package table

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/iridium/id"
	coretable "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/filter"
)

type modalFilterStub struct{}

func (modalFilterStub) GetKey() string                  { return "Region" }
func (modalFilterStub) IsPinned() bool                  { return false }
func (modalFilterStub) IsAboveTable() bool              { return false }
func (modalFilterStub) IsInFilterModal() bool           { return true }
func (modalFilterStub) IsHiddenFromActiveFilters() bool { return false }
func (modalFilterStub) IsHidden() bool                  { return false }
func (modalFilterStub) Component() templ.Component      { return templ.NopComponent }

// The filter popover's trigger shows only a funnel icon (and a count), so it
// had no accessible name.
func TestFilterPopoverTriggerHasAName(t *testing.T) {
	instance := &coretable.TableInstance[struct{}]{
		FEIDable: id.StaticFEIDable("events"),
		Filters:  []filter.ITableFilter[struct{}]{modalFilterStub{}},
	}
	markup := renderTableComponent(t, NewTable(instance).FilterPopover())
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(markup))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	trigger := doc.Find(".ir-filter-popover-trigger")
	if trigger.Length() != 1 {
		t.Fatalf("rendered %d triggers", trigger.Length())
	}
	if got, _ := trigger.Attr("aria-label"); got != "Filters" {
		t.Errorf("trigger aria-label = %q, want Filters", got)
	}
}
