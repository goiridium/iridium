package table_test

import (
	"fmt"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/table"
	tableAction "github.com/goiridium/iridium/core/table/action"
	"github.com/goiridium/iridium/network/wrapper"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type bulkQueryRecord struct {
	ID   uint
	Name string
}

// A bulk action looked each selected row up with its own query: up to the
// selection limit (1000 by default) queries per click. A driver with
// FindByIDs (both built-in drivers) now loads the selection in one, in the
// order selected, and a row that no longer exists is still skipped with a
// warning.
func TestBulkActionLoadsTheSelectionInOneQuery(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&bulkQueryRecord{}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 5; i++ {
		if err := db.Create(&bulkQueryRecord{Name: fmt.Sprint("row ", i)}).Error; err != nil {
			t.Fatal(err)
		}
	}
	var queries atomic.Int32
	if err := db.Callback().Query().After("gorm:query").Register("count_queries", func(*gorm.DB) { queries.Add(1) }); err != nil {
		t.Fatal(err)
	}

	defaults.RegisterDefaultViews()
	d := gormdriver.NewGormDriver[bulkQueryRecord](db)
	var got []uint
	definition := table.NewTable[bulkQueryRecord](d).FEID("records").BulkActions(
		tableAction.NewBulkActionResolvable[bulkQueryRecord]("archive-all").Driver(d).
			Callback(func(ctx *ctxTable.TableBulkAction[bulkQueryRecord]) error {
				for _, model := range ctx.Models {
					got = append(got, model.ID)
				}
				return nil
			}))
	mux := http.NewServeMux()
	definition.Actionable.Execute(wrapper.NewGeneralMux(mux))

	queries.Store(0)
	form := url.Values{"ids": {"4", "2", "99", "5"}}
	request := httptest.NewRequest(http.MethodPost, "/table/bulk-actions/archive-all", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status %d, body %.200q", response.Code, response.Body.String())
	}
	if fmt.Sprint(got) != "[4 2 5]" {
		t.Errorf("the action got rows %v, want [4 2 5] (the rows that exist, in the order selected)", got)
	}
	if n := queries.Load(); n != 1 {
		t.Errorf("loading a selection of 4 rows ran %d queries, want 1", n)
	}
	if trigger := response.Header().Get("HX-Trigger"); !strings.Contains(trigger, "warning") {
		t.Errorf("HX-Trigger %q: the skipped row gave no warning", trigger)
	}
}
