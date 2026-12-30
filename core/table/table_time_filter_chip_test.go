package table_test

import (
	"encoding/json"
	"html"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
)

type clockRow struct {
	ID                        uint
	Note                      string
	Day, At, Clock, At24, Own time.Time
}

// The browser writes the chips of active filters, and a time filter's value
// has its time as 14:30 whatever the box shows, so the table tells it which
// boxes show 2:30 PM. The chip of such a filter read 14:30 beside its box.
func TestATableNamesTheTimeFiltersWhoseBoxShowsAMAndPM(t *testing.T) {
	body := localizedTable(t, "en", "/posts/table", []clockRow{{ID: 1}}, func(definition *table.TableDefinition[clockRow]) {
		definition.Columns(columns.NewText[clockRow]("Note")).Filters(
			filters.NewText[clockRow]("Note"),
			filters.NewTime[clockRow]("Day"),
			filters.NewTime[clockRow]("At").ShowTime(),
			filters.NewTime[clockRow]("Clock").HideCalendar(),
			filters.NewTime[clockRow]("At24").ShowTime().Time24Hr(),
			// Its value is the text its box shows.
			filters.NewTime[clockRow]("Own").ShowTime().DisplayFormat("d/m/Y h:i K"),
		)
	})
	match := regexp.MustCompile(`data-table-config="([^"]*)"`).FindStringSubmatch(body)
	if match == nil {
		t.Fatal("the table rendered no config")
	}
	var tableConfig struct {
		AMPMFilters []string `json:"ampmFilters"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &tableConfig); err != nil {
		t.Fatal(err)
	}
	if want := []string{"At", "Clock"}; !slices.Equal(tableConfig.AMPMFilters, want) {
		t.Errorf("filters with AM and PM: %q, want %q", tableConfig.AMPMFilters, want)
	}
}
