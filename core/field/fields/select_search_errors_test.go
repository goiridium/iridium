package fields

import (
	"errors"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
)

type searchErrorModel struct {
	ID    uint
	Owner string
}

// SearchResultsUsing checked `err != nil && pairs != nil`, so a callback that
// failed the usual way (nil, err) had its error swallowed and showed as "no
// results" without ever being logged.
func TestSearchResultsUsingReportsCallbackErrors(t *testing.T) {
	field := NewSelect[searchErrorModel]("Owner").
		SearchResultsUsing(func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
			return nil, errors.New("directory unavailable")
		})
	if options, err := field.SearchResultsCallback(&ctxform.SelectSearch{}); err == nil {
		t.Fatalf("callback error was swallowed; options %v", options)
	}
}
