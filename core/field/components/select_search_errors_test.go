package components

import (
	"errors"
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type searchErrorModel struct {
	ID    uint
	Owner string
}

// SearchResultsUsing checked `err != nil && pairs != nil`, so a callback that
// failed the usual way (nil, err) had its error swallowed and showed as "no
// results" without ever being logged.
func TestSearchResultsUsingReportsCallbackErrors(t *testing.T) {
	field := NewSelectResolvable[searchErrorModel, string]("Owner").
		SearchResultsUsing(func(*ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
			return nil, errors.New("directory unavailable")
		})
	if options, err := field.SearchResultsCallback(&ctxForm.SelectSearch{}); err == nil {
		t.Fatalf("callback error was swallowed; options %v", options)
	}
}
