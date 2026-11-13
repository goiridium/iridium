package table_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

// paddingFilters is twenty filter keys that name no filter of the table, which
// is the most filters a request may carry.
func paddingFilters(prefix string) string {
	parts := make([]string, 0, 20)
	for i := 0; i < 20; i++ {
		parts = append(parts, fmt.Sprintf("%sfilter[pad%02d]=x", prefix, i))
	}
	return strings.Join(parts, "&")
}

// The disabled filter's lock was appended after the request's filters, and
// with an OnTableRequest hook the result was cut back to twenty filters, so
// twenty junk keys pushed the lock out and the table showed every row.
func TestPaddingFiltersCannotDropADisabledFilterLock(t *testing.T) {
	for _, url := range []string{
		"/events/table/data?" + paddingFilters(""),
		"/events/table/row?" + paddingFilters(""),
	} {
		t.Run(url[:strings.Index(url, "?")], func(t *testing.T) {
			definition := disabledFilterTable(filters.NewSelectFilterResolvable[renderedTableModel]("Status").
				Disabled().
				DefaultValue("shipped")).
				OnTableRequest(func(_ *ctxDriver.Table, state request.TableRequest) request.TableRequest { return state })
			if got := renderedRowIDs(responseBody(t, serveTable(t, definition, url))); got != "1" {
				t.Fatalf("rows %q, want 1: padding filters dropped the disabled filter's lock", got)
			}
		})
	}
}

// A filter OnTableRequest sets is the app's own scope for the request; twenty
// junk keys from the client pushed it out of the cut-back filter list.
func TestPaddingFiltersCannotDropAFilterSetInOnTableRequest(t *testing.T) {
	for _, url := range []string{
		"/events/table?" + paddingFilters("events_"),
		"/events/table/data?" + paddingFilters(""),
	} {
		t.Run(url[:strings.Index(url, "?")], func(t *testing.T) {
			definition := disabledFilterTable(filters.NewSelectFilterResolvable[renderedTableModel]("Status")).
				OnTableRequest(func(_ *ctxDriver.Table, state request.TableRequest) request.TableRequest {
					kept := state.Filters[:0]
					for _, f := range state.Filters {
						if f.Name != "Status" {
							kept = append(kept, f)
						}
					}
					state.Filters = append(kept, request.TableFilter{Name: "Status", Values: []string{"shipped"}})
					return state
				})
			if got := renderedRowIDs(responseBody(t, serveTable(t, definition, url))); got != "1" {
				t.Fatalf("rows %q, want 1: padding filters dropped the filter OnTableRequest set", got)
			}
		})
	}
}
