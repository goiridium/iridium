package table_test

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
)

type countedRow struct {
	ID    uint
	Price int
}

// A number column read "1,300,000" beside a footer that said "Total: 12340
// records" and a pager whose last page was "1234". A table's counts are
// written as its number columns are, and what the page's scripts read stays a
// plain number.
func TestATablesCountsReadAsItsNumberColumnsDo(t *testing.T) {
	rows := make([]countedRow, 12340)
	for i := range rows {
		rows[i] = countedRow{ID: uint(i + 1), Price: 1300000}
	}
	for locale, want := range map[string]struct{ price, total, lastPage, pageSize string }{
		"en": {"1,300,000", "Total: 12,340 records", "1,234", "50"},
		"de": {"1.300.000", "Gesamt: 12.340 Datensätze", "1.234", "50"},
		"ar": {"١٬٣٠٠٬٠٠٠", "الإجمالي: ١٢٬٣٤٠ سجلًا", "١٬٢٣٤", "٥٠"},
	} {
		body := localizedTable(t, locale, "/posts/table/data", rows, func(definition *table.TableDefinition[countedRow]) {
			definition.Columns(columns.NewText[countedRow]("Price").Numeric()).PerPage(10, 50)
		})
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSpace(doc.Find("tbody tr[data-row-id]").First().Find("td").Text()); !strings.Contains(got, want.price) {
			t.Errorf("%s: the number column reads %q, want %q", locale, got, want.price)
		}
		if got := strings.TrimSpace(doc.Find(".ir-table-footer-info").Text()); got != want.total {
			t.Errorf("%s: the footer reads %q, want %q", locale, got, want.total)
		}
		last := doc.Find(".ir-paginator-page-btn").Last()
		if got := strings.TrimSpace(last.Text()); got != want.lastPage {
			t.Errorf("%s: the last page reads %q, want %q", locale, got, want.lastPage)
		}
		if got := last.AttrOr("@click", ""); got != "setPage(1234)" {
			t.Errorf("%s: the last page's button calls %q, want setPage(1234)", locale, got)
		}
		if got := doc.Find("[data-total-records]").AttrOr("data-total-records", ""); got != "12340" {
			t.Errorf("%s: the scripts read a total of %q, want 12340", locale, got)
		}
		config := doc.Find(".ir-table-footer [data-select-config]").AttrOr("data-select-config", "")
		for _, part := range []string{`"optionKeys":["10","50"]`, `"` + want.pageSize + `"]`} {
			if !strings.Contains(config, part) {
				t.Errorf("%s: the page sizes are %s, want %s among them", locale, config, part)
			}
		}
	}
}
