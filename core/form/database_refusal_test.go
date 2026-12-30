package form_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

// errorLines keeps the lines logged at error level.
type errorLines struct {
	mu    sync.Mutex
	lines []string
}

func (l *errorLines) Debug(string, ...any) {}
func (l *errorLines) Info(string, ...any)  {}
func (l *errorLines) Warn(string, ...any)  {}
func (l *errorLines) Error(msg string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(msg, args...))
}

func recordErrorLines(t *testing.T) *errorLines {
	t.Helper()
	recorded, previous := &errorLines{}, logger.Log
	logger.SetLogger(recorded)
	t.Cleanup(func() { logger.SetLogger(previous) })
	return recorded
}

type indexedTeam struct {
	ID   uint
	Name string `gorm:"uniqueIndex"`
}

// A save the database refuses, for a name another team has, tells the user
// only that something went wrong: the driver's error names tables and columns.
// It is for the log and the app's reporter, once each. The line didn't say
// which form it came from, so an app with many had only the database's words.
func TestASaveTheDatabaseRefusesIsLoggedWithItsForm(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[indexedTeam]()
	viewdefaults.RegisterDefaultViews()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(&indexedTeam{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&indexedTeam{Name: "Sales"}).Error; err != nil {
		t.Fatal(err)
	}
	var reported []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reported = append(reported, err) }

	mux := http.NewServeMux()
	form.RegisterRoutes(form.NewFormResolvable("teams/create", form.New[indexedTeam](gormdriver.New[indexedTeam](db)).
		Operation("create").
		Schema(fields.NewInput[indexedTeam]("Name"))), wrapper.NewGeneralMux(mux))
	body, cookies := fillForm(t, mux, "/teams/create/form")
	logged := recordErrorLines(t)
	answer := browserSubmit(t, mux, "/teams/create/form/action", "/teams/create", body, cookies, url.Values{"Name": {"Sales"}})

	const refusal, route = "UNIQUE constraint failed: indexed_teams.name", "POST /teams/create/form/action"
	shown := answer.Body.String()
	if answer.Code != http.StatusInternalServerError || !strings.Contains(shown, i18n.T("errors.internal")) {
		t.Errorf("the save answered %d with %q, want 500 with the general message", answer.Code, shown)
	}
	if strings.Contains(shown, "constraint") || strings.Contains(shown, "indexed_teams") {
		t.Errorf("the user is shown the driver's error: %q", shown)
	}
	if len(logged.lines) != 1 || !strings.Contains(logged.lines[0], refusal) || !strings.Contains(logged.lines[0], route) {
		t.Errorf("logged at error level: %q; want one line with %q and %q", logged.lines, refusal, route)
	}
	if len(reported) != 1 || !strings.Contains(reported[0].Error(), refusal) {
		t.Errorf("reported %v, want the refusal once", reported)
	}
}
