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

// SearchResultsUsingUnordered returned the whole map for every search.
func TestSearchResultsUsingUnorderedFiltersBySearch(t *testing.T) {
	field := NewSelect[searchErrorModel]("Owner").SearchResultsUsingUnordered(map[string]string{
		"ada": "Ada Lovelace", "alan": "Alan Turing", "grace": "Grace Hopper",
	})
	for search, want := range map[string]int{"": 3, "  ": 3, "lovelace": 1, "A": 3, "hop": 1, "zzz": 0} {
		options, err := field.SearchResultsCallback(&ctxform.SelectSearch{Search: search})
		if err != nil {
			t.Fatal(err)
		}
		if got := len(options.Keys()); got != want {
			t.Errorf("search %q: %d results %v, want %d", search, got, options.Keys(), want)
		}
	}
}

// SearchResultsUsing answered what was typed into a box that only Searchable
// added, so a select without it listed the first results and no way to search.
func TestSearchResultsUsingAddsTheSearchBox(t *testing.T) {
	search := func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) { return nil, nil }
	off := func(*ctxform.Field[searchErrorModel]) (bool, error) { return false, nil }
	owner := func() *SelectResolvable[searchErrorModel] { return NewSelect[searchErrorModel]("Owner") }
	for name, tc := range map[string]struct {
		field *SelectResolvable[searchErrorModel]
		box   bool
	}{
		"no search":                             {owner(), false},
		"SearchResultsUsing":                    {owner().SearchResultsUsing(search), true},
		"SearchResultsUsingUnordered":           {owner().SearchResultsUsingUnordered(map[string]string{"1": "Ada"}), true},
		"SearchResultsUsing, then Multiple":     {owner().SearchResultsUsing(search).Multiple(), true},
		"SearchResultsUsing, Searchable(false)": {owner().SearchResultsUsing(search).Searchable(false), false},
		"Searchable(false), SearchResultsUsing": {owner().Searchable(false).SearchResultsUsing(search), false},
		"SearchableFn, SearchResultsUsing":      {owner().SearchableFn(off).SearchResultsUsing(search), false},
	} {
		if box := tc.field.SearchableBool.Get(&ctxform.Field[searchErrorModel]{}); box != tc.box {
			t.Errorf("%s: a search box is shown: %v, want %v", name, box, tc.box)
		}
	}
}
