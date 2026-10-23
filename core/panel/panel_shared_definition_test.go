package panel_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/logger"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
)

// warningLog collects the warnings logged while it is installed.
type warningLog struct {
	mu       sync.Mutex
	warnings []string
}

func captureWarnings(t *testing.T) *warningLog {
	t.Helper()
	log := &warningLog{}
	previous := logger.Log
	logger.SetLogger(log)
	t.Cleanup(func() { logger.SetLogger(previous) })
	previousLevel := logger.GetLevel()
	logger.SetLevel(logger.LevelDebug)
	t.Cleanup(func() { logger.SetLevel(previousLevel) })
	return log
}

func (l *warningLog) Debug(string, ...any) {}
func (l *warningLog) Info(string, ...any)  {}
func (l *warningLog) Error(string, ...any) {}
func (l *warningLog) Warn(msg string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warnings = append(l.warnings, fmt.Sprintf(msg, args...))
}

// mentioning returns the warnings that contain every one of parts.
func (l *warningLog) mentioning(parts ...string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var found []string
	for _, warning := range l.warnings {
		matches := true
		for _, part := range parts {
			matches = matches && strings.Contains(warning, part)
		}
		if matches {
			found = append(found, warning)
		}
	}
	return found
}

// One table definition (or one widget) used by two pages keeps the route
// registered last: both pages' buttons post there and answer to that page's
// checks, so a list page's row actions could answer 403 to users the list
// page allows. Nothing said so; registering it now logs a warning naming
// both routes. A resource in two panels registers the same routes in each
// and is not warned about.
func TestDefinitionSharedByTwoPagesIsLogged(t *testing.T) {
	defaults.RegisterDefaultViews()
	batch.RegisterTableViews[panelWidgetRecord]()
	rows := []panelWidgetRecord{{ID: 1, Status: "open"}}
	newTable := func() *table.TableDefinition[panelWidgetRecord] {
		return table.NewTable[panelWidgetRecord](nil).
			Driver(slicedriver.NewSliceDriver(&rows, nil)).
			Columns(tableComponents.NewTextColumnResolvable[panelWidgetRecord]("Status")).
			RowActions(tableAction.NewRowActionResolvable[panelWidgetRecord]("archive", nil).
				Callback(func(*ctxTable.TableRowAction[panelWidgetRecord]) error { return nil }))
	}

	t.Run("a table definition on two pages", func(t *testing.T) {
		log := captureWarnings(t)
		shared := newTable()
		orders := resource.NewResource[panelWidgetRecord]("Orders").Pages(
			pagepanel.NewPanelTablePage[panelWidgetRecord]("list", "list", shared))
		dashboard := pagepanel.NewCustomPanelPage("Dashboard", "dashboard").
			HeaderWidgets(tableWidget.NewTableWidgetResolvable("recent", shared))
		panel.NewPanel(http.NewServeMux()).Path("admin").PanelItems(orders, dashboard).RegisterRoutes()
		if len(log.mentioning(`"archive"`, "/orders/list", "/dashboard/recent")) == 0 {
			t.Fatalf("no warning names the archive action's two routes; warnings: %q", log.warnings)
		}
	})

	t.Run("a widget on two pages", func(t *testing.T) {
		log := captureWarnings(t)
		recent := tableWidget.NewTableWidgetResolvable("recent", newTable())
		panel.NewPanel(http.NewServeMux()).Path("admin").PanelItems(
			pagepanel.NewCustomPanelPage("Dashboard", "dashboard").HeaderWidgets(recent),
			pagepanel.NewCustomPanelPage("Reports", "reports").FooterWidgets(recent),
		).RegisterRoutes()
		if len(log.mentioning("widget", "at /dashboard/recent", "at /reports")) == 0 {
			t.Fatalf("no warning names the widget's two slugs; warnings: %q", log.warnings)
		}
	})

	t.Run("one definition per page, in two panels", func(t *testing.T) {
		log := captureWarnings(t)
		orders := resource.NewResource[panelWidgetRecord]("Orders").Pages(
			pagepanel.NewPanelTablePage[panelWidgetRecord]("list", "list", newTable()).
				HeaderWidgets(tableWidget.NewTableWidgetResolvable("recent", newTable())))
		panel.NewPanel(http.NewServeMux()).Path("admin").PanelItems(orders).RegisterRoutes()
		panel.NewPanel(http.NewServeMux()).Path("staff").PanelItems(orders).RegisterRoutes()
		if found := log.mentioning("registered at"); len(found) != 0 {
			t.Fatalf("pages with their own definitions were warned about: %q", found)
		}
	})
}
