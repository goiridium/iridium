package table_test

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
)

type codedRow struct {
	ID     string
	Status string
}

// An HTML id takes letters, digits, "-" and "_". Keys that differ only in
// other characters, such as 日本語 and .., still give their rows' selection
// boxes and inline selects ids of their own.
func TestRowsHaveHTMLIDsOfTheirOwnWhateverTheirKeys(t *testing.T) {
	rows := []codedRow{{ID: "日本語"}, {ID: ".."}, {ID: "a b"}, {ID: "a/b"}, {ID: "a_b"}, {ID: "7"}}
	body := localizedTable(t, "en", "/posts/table/data", rows, func(definition *table.TableDefinition[codedRow]) {
		definition.
			Columns(columns.NewSelect[codedRow]("Status").
				Options([]collections.Pair[string, string]{collections.Option("open", "Open")}).
				AuthorizeUsing(func(*ctxtable.InlineEdit[codedRow]) bool { return true }).
				UpdateUsing(func(string, *ctxtable.InlineEdit[codedRow]) error { return nil })).
			BulkActions(tableactions.NewBulkAction[codedRow]("archive"))
	})
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if boxes := doc.Find("tbody [data-table-select-row]").Length(); boxes != len(rows) {
		t.Fatalf("the table has %d selection boxes, want %d", boxes, len(rows))
	}
	count := map[string]int{}
	doc.Find("tbody [id]").Each(func(_ int, element *goquery.Selection) { count[element.AttrOr("id", "")]++ })
	for id, n := range count {
		if n > 1 {
			t.Errorf("%d elements have the id %q", n, id)
		}
	}
	// A key an id can hold is in it as it is.
	for _, id := range []string{"select-posts-7", "posts-Status-7", "select-posts-a_b"} {
		if count[id] != 1 {
			t.Errorf("no element has the id %q", id)
		}
	}
}
