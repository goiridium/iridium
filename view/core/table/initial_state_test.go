package table_test

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/iridium/id"
	coretable "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/network/request"
	tableview "github.com/iridiumgo/iridium/view/core/table"
)

type regionFilter struct{}

func (regionFilter) GetKey() string                  { return "Region" }
func (regionFilter) IsPinned() bool                  { return false }
func (regionFilter) IsAboveTable() bool              { return false }
func (regionFilter) IsInFilterModal() bool           { return false }
func (regionFilter) IsHiddenFromActiveFilters() bool { return false }
func (regionFilter) IsHidden() bool                  { return false }
func (regionFilter) Component() templ.Component      { return templ.NopComponent }

// Filters and sorts from the URL or saved state for filters or columns the
// table no longer has (renamed or removed) went into the page's initial state
// and showed as chips, though the server ignored them.
func TestInitialStateHoldsOnlyKnownFiltersAndSortableColumns(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	name := components.NewTextColumnResolvable[struct{}]("Name").Sortable().Resolve(&ctxDriver.Column{})
	notes := components.NewTextColumnResolvable[struct{}]("Notes").Resolve(&ctxDriver.Column{})
	instance := &coretable.TableInstance[struct{}]{
		FEIDable: id.StaticFEIDable("events"),
		Columns:  []column.IColumnConcrete[struct{}]{name, notes},
		Filters:  []filter.ITableFilter[struct{}]{regionFilter{}},
		TableRequest: request.TableRequest{
			Filters: []request.TableFilter{{Name: "Region", Values: []string{"North"}}, {Name: "Renamed", Values: []string{"x"}}},
			Sort:    []request.TableSort{{Column: "Name", Direction: "asc"}, {Column: "Notes", Direction: "desc"}, {Column: "Gone", Direction: "asc"}},
			Page:    1,
			PerPage: 10,
		},
	}
	var out bytes.Buffer
	ctx := context.WithValue(context.Background(), ctxkeys.PanelPath, "/admin")
	if err := tableview.NewTable(instance).Component().Render(ctx, &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	raw, _ := doc.Find("[data-table-config]").Attr("data-table-config")
	var config struct {
		InitialState struct {
			Filters   map[string]any    `json:"filters"`
			Sorts     map[string]string `json:"sorts"`
			SortOrder []string          `json:"sortOrder"`
		} `json:"initialState"`
	}
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		t.Fatalf("config %q: %v", raw, err)
	}
	if _, ok := config.InitialState.Filters["Renamed"]; ok || len(config.InitialState.Filters) != 1 {
		t.Errorf("initial filters = %v, want Region only", config.InitialState.Filters)
	}
	if want := map[string]string{"Name": "asc"}; !reflect.DeepEqual(config.InitialState.Sorts, want) {
		t.Errorf("initial sorts = %v, want %v", config.InitialState.Sorts, want)
	}
	if !reflect.DeepEqual(config.InitialState.SortOrder, []string{"Name"}) {
		t.Errorf("sort order = %v", config.InitialState.SortOrder)
	}
}

type labelledRegionFilter struct{ regionFilter }

func (labelledRegionFilter) GetLabel() string { return "City region" }

// Active filter chips showed the filter's key; the table's config now names
// each filter by its label for them.
func TestTheTableConfigNamesItsFiltersForTheChips(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	instance := &coretable.TableInstance[struct{}]{
		FEIDable:     id.StaticFEIDable("cities"),
		Filters:      []filter.ITableFilter[struct{}]{labelledRegionFilter{}},
		TableRequest: request.TableRequest{Page: 1, PerPage: 10},
	}
	var out bytes.Buffer
	ctx := context.WithValue(context.Background(), ctxkeys.PanelPath, "/admin")
	if err := tableview.NewTable(instance).Component().Render(ctx, &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	raw, _ := doc.Find("[data-table-config]").Attr("data-table-config")
	var config struct {
		FilterNames map[string]string `json:"filterNames"`
	}
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		t.Fatalf("config %q: %v", raw, err)
	}
	if want := map[string]string{"Region": "City region"}; !reflect.DeepEqual(config.FilterNames, want) {
		t.Errorf("filterNames = %v, want %v", config.FilterNames, want)
	}
}
