package table_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/network/routes"
)

var (
	renderedRowID    = regexp.MustCompile(`data-row-id="(\d+)"`)
	alpineExpression = regexp.MustCompile(`\s((?:x-|:|@)[\w.:-]+="[^"]*")`)
)

// Alpine keeps each expression it compiles for as long as the page is open. A
// row action's held its row's address, so a live table left open for days took
// more memory with every new row, and gave none of it back.
func TestEveryRowHasTheSameExpressions(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
	d := slicedriver.New(&rows, nil)
	run := func(*ctxtable.TableRowAction[renderedTableModel]) error { return nil }
	definition := table.New[renderedTableModel](d).ID("events").
		BulkActions(tableactions.NewBulkAction[renderedTableModel]("archive-all").Driver(d).
			Callback(func(*ctxtable.TableBulkAction[renderedTableModel]) error { return nil })).
		RowActions(tableactions.NewRowAction[renderedTableModel]("archive").Driver(d).Callback(run)).
		RightClickContextMenu().
		GroupedActions(tableactions.NewRowGroupedActions[renderedTableModel]().MenuActions(
			actions.NewMenuAction[*ctxtable.TableRowAction[renderedTableModel], renderedTableModel]("pin").Callback(run))).
		Click(run)

	markup, expressions := map[string]string{}, map[string][]string{}
	for _, part := range strings.Split(renderBody(t, definition), "<tr")[1:] {
		id := renderedRowID.FindStringSubmatch(part)
		if id == nil {
			continue
		}
		row, _, _ := strings.Cut(part, "</tr>")
		markup[id[1]] = row
		for _, found := range alpineExpression.FindAllStringSubmatch(row, -1) {
			expressions[id[1]] = append(expressions[id[1]], found[1])
		}
	}
	for _, id := range []string{"1", "2"} {
		for _, action := range []string{"archive", "pin", routes.TableRowClick} {
			if !regexp.MustCompile(` data-action-url="[^"]*/` + id + `/[^"]*` + action + `"`).MatchString(markup[id]) {
				t.Errorf("row %s has no address for %s: %s", id, action, markup[id])
			}
		}
	}
	if !slices.Equal(expressions["1"], expressions["2"]) {
		t.Errorf("the rows' expressions differ:\n%s\n\n%s", strings.Join(expressions["1"], "\n"), strings.Join(expressions["2"], "\n"))
	}
}
