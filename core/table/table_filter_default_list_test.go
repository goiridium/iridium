package table_test

import (
	"encoding/json"
	"html"
	"regexp"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
)

// A Multiple filter's DefaultValueArr applied only its first value: the table
// showed the "shipped" rows alone and seeded the client with "shipped", where
// the default named shipped and pending. Every default value applies now, and
// the client is seeded with the list.
func TestMultipleFilterAppliesEveryDefaultValue(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}, {ID: 3, Status: "lost"}}
	definition := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("events").
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
		Filters(filter.NewSelectFilterResolvable[renderedTableModel]("Status").
			Multiple().
			Options([]collections.Pair[string, string]{
				{Key: "shipped", Value: "Shipped"},
				{Key: "pending", Value: "Pending"},
				{Key: "lost", Value: "Lost"},
			}).
			DefaultValueArr([]string{"shipped", "pending"}))

	body := responseBody(t, serveTable(t, definition, "/events/table"))
	if got := renderedRowIDs(body); got != "1,2" {
		t.Fatalf("rows %q, want 1,2: the default's second value was dropped", got)
	}
	match := regexp.MustCompile(`data-table-config="([^"]*)"`).FindStringSubmatch(body)
	if match == nil {
		t.Fatal("the table rendered no config")
	}
	var config struct {
		DefaultFilters map[string]any `json:"defaultFilters"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &config); err != nil {
		t.Fatal(err)
	}
	if got, ok := config.DefaultFilters["Status"].([]any); !ok || len(got) != 2 || got[0] != "shipped" || got[1] != "pending" {
		t.Fatalf("defaultFilters Status = %#v, want [shipped pending]", config.DefaultFilters["Status"])
	}
}
