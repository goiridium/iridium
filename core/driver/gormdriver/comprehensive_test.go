package gormdriver_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/drivertest"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/request"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// newSQLiteDB opens a fresh SQLite in-memory database and auto-migrates the
// supplied models.
func newSQLiteDB(t *testing.T, models ...any) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open SQLite: %v", err)
	}
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}
	return db
}

// newTestDriver returns a driver.IDriver[TestModel] backed by a fresh SQLite
// in-memory database.
func newTestDriver(t *testing.T) driver.IDriver[drivertest.TestModel] {
	t.Helper()
	db := newSQLiteDB(t, &drivertest.TestModel{})
	return gormdriver.NewGormDriver[drivertest.TestModel](db)
}

// newTestDriverRaw returns the concrete *GormDriver so that GORM-specific
// configuration methods (e.g. GlobalQuery) are accessible.
func newTestDriverRaw(t *testing.T) (*gormdriver.GormDriver[drivertest.TestModel], *gorm.DB) {
	t.Helper()
	db := newSQLiteDB(t, &drivertest.TestModel{})
	return gormdriver.NewGormDriver[drivertest.TestModel](db), db
}

// colCtx is a convenience wrapper around drivertest.NewCtx kept local for
// readability when constructing test contexts inline.
func colCtx(req request.TableRequest) *ctxDriver.Column {
	return drivertest.NewCtx(req)
}

// -----------------------------------------------------------------------
// Shared behavioural suite - SQLite backend
// -----------------------------------------------------------------------

func TestGormDriver_BehaviouralSuite_SQLite(t *testing.T) {
	drivertest.RunBehaviouralSuite(t, func(t *testing.T) driver.IDriver[drivertest.TestModel] {
		return newTestDriver(t)
	})
}

func TestGormDriver_ScopedSuite_SQLite(t *testing.T) {
	drivertest.RunScopedSuite(t, func(t *testing.T) (driver.IDriver[drivertest.TestModel], driver.IDriver[drivertest.TestModel]) {
		db := newSQLiteDB(t, &drivertest.TestModel{})
		scoped := gormdriver.NewGormDriver[drivertest.TestModel](db).WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
			return q.Where("status = ?", drivertest.ScopeStatus)
		})
		return scoped, gormdriver.NewGormDriver[drivertest.TestModel](db)
	})
}

// -----------------------------------------------------------------------
// GlobalQuery scope
// -----------------------------------------------------------------------

func TestGormDriver_GlobalQuery_AppliesToListQuery(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)

	db.Create(&[]drivertest.TestModel{
		{Name: "visible", Score: 10},
		{Name: "hidden", Score: 0},
	})

	// GlobalQuery hides rows where Score = 0.
	d.WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Where("score > 0")
	})

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Errorf("expected 1 row after GlobalQuery scope, got %d", res.Count)
	}
	if len(res.Rows) > 0 && res.Rows[0].Model.Name != "visible" {
		t.Errorf("expected Name %q, got %q", "visible", res.Rows[0].Model.Name)
	}
}

func TestGormDriver_GlobalQuery_AppliesToFindByID(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)

	item := &drivertest.TestModel{Name: "item", Score: 0}
	db.Create(item)

	// GlobalQuery that would exclude Score = 0.
	d = d.WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Where("score > 0")
	})

	_, err := d.FindByID(context.Background(), fmt.Sprint(item.ID))
	if err == nil {
		t.Error("expected FindByID to fail when record is excluded by GlobalQuery")
	}
}

func TestGormDriver_GlobalQuery_ScopesUpdateReload(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)

	item := &drivertest.TestModel{Name: "hidden", Score: 0}
	if err := db.Create(item).Error; err != nil {
		t.Fatalf("seed item: %v", err)
	}

	d = d.WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Where("score > 0")
	})

	item.Name = "must-not-update"
	if _, err := d.Update(context.Background(), item); err == nil {
		t.Fatal("expected update of a record outside GlobalQuery scope to fail")
	}

	var stored drivertest.TestModel
	if err := db.First(&stored, item.ID).Error; err != nil {
		t.Fatalf("reload hidden item: %v", err)
	}
	if stored.Name != "hidden" {
		t.Fatalf("hidden item was mutated through scoped update: %q", stored.Name)
	}
}

// -----------------------------------------------------------------------
// Auto-preload of nested relationships
// -----------------------------------------------------------------------

func TestGormDriver_AutoPreload_NestedFieldTriggersPreload(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestUser{}, &drivertest.TestModelWithUser{})

	user := &drivertest.TestUser{Name: "Alice"}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("Create TestUser: %v", err)
	}
	item := &drivertest.TestModelWithUser{Title: "Doc1", UserID: user.ID}
	if err := db.Create(item).Error; err != nil {
		t.Fatalf("Create TestModelWithUser: %v", err)
	}

	d := gormdriver.NewGormDriver[drivertest.TestModelWithUser](db)

	// A column key of "User.Name" must trigger auto-preload of the User
	// relation.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithUser](
			drivertest.Col[drivertest.TestModelWithUser]("Title"),
			drivertest.Col[drivertest.TestModelWithUser]("User.Name"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Fatalf("expected 1 row, got %d", res.Count)
	}
	if res.Rows[0].Model.User.Name != "Alice" {
		t.Errorf("User.Name: expected %q, got %q (relation not preloaded?)",
			"Alice", res.Rows[0].Model.User.Name)
	}
}

func TestGormDriver_AutoPreload_NotDuplicatedWhenAlreadyPreloadedInGlobalQuery(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestUser{}, &drivertest.TestModelWithUser{})

	user := &drivertest.TestUser{Name: "Bob"}
	db.Create(user)
	db.Create(&drivertest.TestModelWithUser{Title: "Doc2", UserID: user.ID})

	d := gormdriver.NewGormDriver[drivertest.TestModelWithUser](db)
	// Explicitly preload in GlobalQuery - the driver must not add a second
	// Preload clause for the same association.
	d = d.WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Preload("User")
	})

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithUser](
			drivertest.Col[drivertest.TestModelWithUser]("Title"),
			drivertest.Col[drivertest.TestModelWithUser]("User.Name"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Fatalf("expected 1 row, got %d", res.Count)
	}
	if res.Rows[0].Model.User.Name != "Bob" {
		t.Errorf("User.Name: expected %q, got %q", "Bob", res.Rows[0].Model.User.Name)
	}
}

func TestGormDriver_FindByID_WithExplicitRelation(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestUser{}, &drivertest.TestModelWithUser{})

	user := &drivertest.TestUser{Name: "Carol"}
	db.Create(user)
	item := &drivertest.TestModelWithUser{Title: "Doc3", UserID: user.ID}
	db.Create(item)

	d := gormdriver.NewGormDriver[drivertest.TestModelWithUser](db)

	found, err := d.FindByID(context.Background(), fmt.Sprint(item.ID), "User")
	if err != nil {
		t.Fatalf("FindByID with relation: %v", err)
	}
	if found.User.Name != "Carol" {
		t.Errorf("User.Name: expected %q, got %q (relation not loaded)", "Carol", found.User.Name)
	}
}

// -----------------------------------------------------------------------
// Update - reload from DB after save
// -----------------------------------------------------------------------

func TestGormDriver_Update_ReloadsFromDB(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)

	created, err := d.Create(context.Background(), &drivertest.TestModel{Name: "Original", Score: 1})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	item := created[0]
	item.Name = "Updated"
	item.Score = 99

	updated, err := d.Update(context.Background(), item)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	// The driver must re-read from the DB after saving so that any GORM hooks,
	// default values, or trigger-modified columns are reflected.
	var fromDB drivertest.TestModel
	if err := db.First(&fromDB, item.ID).Error; err != nil {
		t.Fatalf("direct DB First: %v", err)
	}
	if updated[0].Name != fromDB.Name {
		t.Errorf("returned Name %q != DB Name %q (Update did not reload)", updated[0].Name, fromDB.Name)
	}
	if updated[0].Score != fromDB.Score {
		t.Errorf("returned Score %d != DB Score %d (Update did not reload)", updated[0].Score, fromDB.Score)
	}
}

func TestGormDriver_UpdatePersistsZeroValues(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)

	created, err := d.Create(context.Background(), &drivertest.TestModel{Name: "Original", Score: 99})
	if err != nil {
		t.Fatal(err)
	}
	item := created[0]
	item.Name = ""
	item.Score = 0

	updated, err := d.Update(context.Background(), item)
	if err != nil {
		t.Fatal(err)
	}
	if updated[0].Name != "" || updated[0].Score != 0 {
		t.Fatalf("expected zero values in the returned model, got %#v", updated[0])
	}

	var stored drivertest.TestModel
	if err := db.First(&stored, item.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Name != "" || stored.Score != 0 {
		t.Fatalf("expected zero values in storage, got %#v", stored)
	}
}

// -----------------------------------------------------------------------
// Upsert via clause.OnConflict
// -----------------------------------------------------------------------

func TestGormDriver_Upsert_ConflictUpdatesExistingRow(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)

	// Seed a row directly.
	seed := &drivertest.TestModel{Name: "Original", Score: 5}
	if err := db.Create(seed).Error; err != nil {
		t.Fatalf("seed Create: %v", err)
	}

	// Upsert with the same primary key must update, not insert.
	_, err := d.Upsert(context.Background(), &drivertest.TestModel{ID: seed.ID, Name: "Upserted", Score: 50})
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	var count int64
	db.Model(&drivertest.TestModel{}).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 row after Upsert, got %d (duplicate created?)", count)
	}

	var row drivertest.TestModel
	db.First(&row, seed.ID)
	if row.Name != "Upserted" {
		t.Errorf("Name: expected %q after Upsert, got %q", "Upserted", row.Name)
	}
}

func TestGormDriver_Upsert_InsertsWhenNoConflict(t *testing.T) {
	t.Parallel()
	d, _ := newTestDriverRaw(t)

	results, err := d.Upsert(context.Background(), &drivertest.TestModel{Name: "NewRow", Score: 3})
	if err != nil {
		t.Fatalf("Upsert (insert): %v", err)
	}
	if results[0].ID == 0 {
		t.Error("expected non-zero ID after Upsert insert")
	}
}

// -----------------------------------------------------------------------
// Filter via custom GORM callback
// -----------------------------------------------------------------------

func TestGormDriver_FilterCallback_AppliedCorrectly(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)

	db.Create(&[]drivertest.TestModel{
		{Name: "Alice", Status: "open"},
		{Name: "Bob", Status: "closed"},
		{Name: "Carol", Status: "open"},
	})

	d = d.WithFilter("Status", func(q *gorm.DB, filter driver.Filter) *gorm.DB {
		return q.Where("status = ?", filter.Get())
	})
	filters := drivertest.Filters[drivertest.TestModel](
		&drivertest.TestFilter[drivertest.TestModel]{Key: "Status"},
	)

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		filters,
		colCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Filters: []request.TableFilter{{Name: "Status", Values: []string{"open"}}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery with filter: %v", err)
	}
	if res.Count != 2 {
		t.Errorf("expected 2 rows with Status=open, got %d", res.Count)
	}
}

func TestGormDriver_FilterCallback_SkippedOnEmptyValue(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)
	db.Create(&[]drivertest.TestModel{{Name: "A"}, {Name: "B"}, {Name: "C"}})

	callbackRuns := 0
	d = d.WithFilter("Status", func(q *gorm.DB, _ driver.Filter) *gorm.DB {
		callbackRuns++
		return q
	})
	filters := drivertest.Filters[drivertest.TestModel](
		&drivertest.TestFilter[drivertest.TestModel]{Key: "Status"},
	)

	_, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		filters,
		colCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Filters: []request.TableFilter{{Name: "Status"}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if callbackRuns != 0 {
		t.Errorf("filter callback should be skipped on empty value, ran %d time(s)", callbackRuns)
	}
}

func TestGormDriver_FilterCallback_FilterWithNoMatchingDefinitionSkipped(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)
	db.Create(&[]drivertest.TestModel{{Name: "A"}, {Name: "B"}})

	// Request references a filter key that has no corresponding IDriverFilter
	// definition - the GORM driver should silently ignore it.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		nil,
		colCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Filters: []request.TableFilter{{Name: "unknown_field", Values: []string{"something"}}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 2 {
		t.Errorf("expected 2 rows (undefined filter ignored), got %d", res.Count)
	}
}

// -----------------------------------------------------------------------
// Sort - custom GORM callback
// -----------------------------------------------------------------------

func TestGormDriver_CustomSortCallback_InvokedAndOverridesDefault(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)

	db.Create(&[]drivertest.TestModel{
		{Name: "A", Score: 3},
		{Name: "B", Score: 1},
		{Name: "C", Score: 2},
	})

	callbackInvoked := false
	col := &drivertest.TestColumn[drivertest.TestModel]{
		Key:      "Name",
		Sortable: true,
	}
	d = d.WithSort("Name", func(q *gorm.DB, _ driver.Sort) *gorm.DB {
		callbackInvoked = true
		return q.Order("score asc")
	})

	res, err := drivertest.ListQuery(d,
		[]*drivertest.TestColumn[drivertest.TestModel]{col},
		nil,
		colCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "Name", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery with custom sort: %v", err)
	}
	if !callbackInvoked {
		t.Error("expected custom sort callback to be invoked")
	}
	// Score ascending: B(1), C(2), A(3).
	want := []string{"B", "C", "A"}
	for i, name := range want {
		if res.Rows[i].Model.Name != name {
			t.Errorf("custom sort row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
		}
	}
}

func TestGormDriver_DefaultSortResolvesGoFieldNamesToSchemaColumns(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)
	older := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	newer := older.AddDate(0, 0, 1)
	db.Create(&[]drivertest.TestModel{
		{Name: "newer", CreatedAt: newer},
		{Name: "older", CreatedAt: older},
	})

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.SortableCol[drivertest.TestModel]("CreatedAt")),
		nil,
		colCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "CreatedAt", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery sort by embedded timestamp: %v", err)
	}
	if len(res.Rows) != 2 {
		t.Fatalf("expected two sorted rows, got %d", len(res.Rows))
	}
	if got := res.Rows[0].Model.Name; got != "older" {
		t.Fatalf("expected schema-backed CreatedAt sort to return older first, got %q", got)
	}
}

func TestGormDriver_CustomSortCallback_NotCalledForDifferentColumn(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)
	db.Create(&[]drivertest.TestModel{{Name: "A"}, {Name: "B"}})

	callbackInvoked := false
	col := &drivertest.TestColumn[drivertest.TestModel]{
		Key:      "Name",
		Sortable: true,
	}
	d = d.WithSort("Name", func(q *gorm.DB, _ driver.Sort) *gorm.DB {
		callbackInvoked = true
		return q
	})

	// Sort request targets "Score", not "Name" - callback must not fire.
	_, err := drivertest.ListQuery(d,
		[]*drivertest.TestColumn[drivertest.TestModel]{col},
		nil,
		colCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "Score", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if callbackInvoked {
		t.Error("custom sort callback must not be invoked for a different column")
	}
}

func TestGormDriver_DefaultSortMapsModelFieldToDatabaseColumn(t *testing.T) {
	t.Parallel()
	d, db := newTestDriverRaw(t)
	early := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	late := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	db.Create(&drivertest.TestModel{Name: "late", CreatedAt: late})
	db.Create(&drivertest.TestModel{Name: "early", CreatedAt: early})

	res, err := drivertest.ListQuery(d,
		[]*drivertest.TestColumn[drivertest.TestModel]{drivertest.SortableCol[drivertest.TestModel]("CreatedAt")},
		nil,
		colCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "CreatedAt", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery with model-field sort: %v", err)
	}
	if len(res.Rows) != 2 || res.Rows[0].Model.Name != "early" || res.Rows[1].Model.Name != "late" {
		t.Fatalf("expected CreatedAt ascending order, got %#v", res.Rows)
	}
}

// -----------------------------------------------------------------------
// Postgres integration tests
//
// These tests are skipped unless TEST_POSTGRES_DSN is set in the environment.
// They exercise the same operations against a real Postgres instance to catch
// any SQLite/Postgres behavioural differences.
//
// Example usage:
//
//	TEST_POSTGRES_DSN="host=localhost user=iridium password=secret dbname=iridium_test sslmode=disable" \
//	  go test ./core/driver/gormdriver/... -run TestGormDriver_Postgres
// -----------------------------------------------------------------------

func TestGormDriver_Postgres_CRUD(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres integration test")
	}

	db := openPostgresDB(t, dsn)
	setupPostgresSchema(t, db)
	d := gormdriver.NewGormDriver[drivertest.TestModel](db)

	t.Run("Create_and_FindByID", func(t *testing.T) {
		created, err := d.Create(context.Background(), &drivertest.TestModel{Name: "PG Alice"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		found, err := d.FindByID(context.Background(), fmt.Sprint(created[0].ID))
		if err != nil {
			t.Fatalf("FindByID: %v", err)
		}
		if found.Name != "PG Alice" {
			t.Errorf("Name: expected %q, got %q", "PG Alice", found.Name)
		}
	})

	t.Run("Update_persists", func(t *testing.T) {
		created, err := d.Create(context.Background(), &drivertest.TestModel{Name: "before"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		item := created[0]
		item.Name = "after"
		if _, err := d.Update(context.Background(), item); err != nil {
			t.Fatalf("Update: %v", err)
		}
		found, err := d.FindByID(context.Background(), fmt.Sprint(item.ID))
		if err != nil {
			t.Fatalf("FindByID after Update: %v", err)
		}
		if found.Name != "after" {
			t.Errorf("Name: expected %q, got %q", "after", found.Name)
		}
	})

	t.Run("Delete_removes_row", func(t *testing.T) {
		created, err := d.Create(context.Background(), &drivertest.TestModel{Name: "to-delete"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := d.Delete(context.Background(), created[0]); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		_, err = d.FindByID(context.Background(), fmt.Sprint(created[0].ID))
		if err == nil {
			t.Error("expected error after Delete - record still retrievable")
		}
	})

	t.Run("ListQuery_pagination", func(t *testing.T) {
		db.Exec("TRUNCATE test_models RESTART IDENTITY")
		for i := 0; i < 5; i++ {
			d.Create(context.Background(), &drivertest.TestModel{Name: fmt.Sprintf("pg%d", i)}) //nolint:errcheck
		}
		res, err := drivertest.ListQuery(d,
			drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
			nil,
			drivertest.NewCtx(request.TableRequest{Page: 1, PerPage: 3}),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if res.Count != 5 {
			t.Errorf("total count: expected 5, got %d", res.Count)
		}
		if len(res.Rows) != 3 {
			t.Errorf("rows on page 1: expected 3, got %d", len(res.Rows))
		}
	})

	t.Run("ListQuery_sort_ascending", func(t *testing.T) {
		db.Exec("TRUNCATE test_models RESTART IDENTITY")
		d.Create(context.Background(), &drivertest.TestModel{Name: "Gamma"}) //nolint:errcheck
		d.Create(context.Background(), &drivertest.TestModel{Name: "Alpha"}) //nolint:errcheck
		d.Create(context.Background(), &drivertest.TestModel{Name: "Beta"})  //nolint:errcheck

		res, err := drivertest.ListQuery(d,
			drivertest.Cols[drivertest.TestModel](drivertest.SortableCol[drivertest.TestModel]("Name")),
			nil,
			drivertest.NewCtx(request.TableRequest{
				Page:    1,
				PerPage: 10,
				Sort:    []request.TableSort{{Column: "Name", Direction: enum.SortDirectionAscending}},
			}),
		)
		if err != nil {
			t.Fatalf("ListQuery sort asc: %v", err)
		}
		want := []string{"Alpha", "Beta", "Gamma"}
		for i, name := range want {
			if res.Rows[i].Model.Name != name {
				t.Errorf("sort asc row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
			}
		}
	})

	t.Run("Upsert_OnConflict", func(t *testing.T) {
		db.Exec("TRUNCATE test_models RESTART IDENTITY")
		seed, err := d.Create(context.Background(), &drivertest.TestModel{Name: "original", Score: 1})
		if err != nil {
			t.Fatalf("seed Create: %v", err)
		}
		_, err = d.Upsert(context.Background(), &drivertest.TestModel{ID: seed[0].ID, Name: "upserted", Score: 99})
		if err != nil {
			t.Fatalf("Upsert: %v", err)
		}
		found, err := d.FindByID(context.Background(), fmt.Sprint(seed[0].ID))
		if err != nil {
			t.Fatalf("FindByID after Upsert: %v", err)
		}
		if found.Name != "upserted" {
			t.Errorf("Name: expected %q, got %q", "upserted", found.Name)
		}
	})
}

// -----------------------------------------------------------------------
// Relationship preloading via explicit GetRelationshipName()
// -----------------------------------------------------------------------

func TestGormDriver_RelCol_TriggersPreload(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestUser{}, &drivertest.TestModelWithUser{})

	user := &drivertest.TestUser{Name: "RelColUser"}
	db.Create(user)
	db.Create(&drivertest.TestModelWithUser{Title: "RelColDoc", UserID: user.ID})

	d := gormdriver.NewGormDriver[drivertest.TestModelWithUser](db)

	// Use RelCol - the column key is "Title" (no dot) but the relationship
	// name is explicitly "User". The driver must preload User via the
	// GetRelationshipName() path, not dot-sniffing.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithUser](
			drivertest.Col[drivertest.TestModelWithUser]("Title"),
			drivertest.RelCol[drivertest.TestModelWithUser]("UserID", "User"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Fatalf("expected 1 row, got %d", res.Count)
	}
	if res.Rows[0].Model.User.Name != "RelColUser" {
		t.Errorf("User.Name: expected %q, got %q (RelCol preload failed)",
			"RelColUser", res.Rows[0].Model.User.Name)
	}
}

func TestGormDriver_RelCol_AndDotSniffing_NoDuplicate(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestUser{}, &drivertest.TestModelWithUser{})

	user := &drivertest.TestUser{Name: "DualPath"}
	db.Create(user)
	db.Create(&drivertest.TestModelWithUser{Title: "DualDoc", UserID: user.ID})

	d := gormdriver.NewGormDriver[drivertest.TestModelWithUser](db)

	// Both a dotted column key AND an explicit RelCol point to "User".
	// The driver must not Preload("User") twice - that would error or
	// produce duplicate rows in some GORM versions.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithUser](
			drivertest.Col[drivertest.TestModelWithUser]("User.Name"),         // dot-sniffing path
			drivertest.RelCol[drivertest.TestModelWithUser]("UserID", "User"), // explicit path
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Fatalf("expected 1 row, got %d", res.Count)
	}
	if res.Rows[0].Model.User.Name != "DualPath" {
		t.Errorf("User.Name: expected %q, got %q", "DualPath", res.Rows[0].Model.User.Name)
	}
}

// -----------------------------------------------------------------------
// HasMany relationship preloading
// -----------------------------------------------------------------------

func TestGormDriver_HasMany_PreloadedViaFindByID(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestModelWithHasMany{}, &drivertest.TestComment{})

	parent := &drivertest.TestModelWithHasMany{Name: "ParentItem"}
	db.Create(parent)
	db.Create(&drivertest.TestComment{ParentID: parent.ID, Body: "comment-1"})
	db.Create(&drivertest.TestComment{ParentID: parent.ID, Body: "comment-2"})

	d := gormdriver.NewGormDriver[drivertest.TestModelWithHasMany](db)

	// HasMany slice fields (Comments.Body) can't be used as flat column keys
	// in ListQuery, so verify preloading through FindByID.
	found, err := d.FindByID(context.Background(), fmt.Sprint(parent.ID), "Comments")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if len(found.Comments) != 2 {
		t.Errorf("expected 2 comments, got %d (HasMany not preloaded?)",
			len(found.Comments))
	}
}

func TestGormDriver_HasMany_PreloadedViaRelCol(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestModelWithHasMany{}, &drivertest.TestComment{})

	parent := &drivertest.TestModelWithHasMany{Name: "RelColParent"}
	db.Create(parent)
	db.Create(&drivertest.TestComment{ParentID: parent.ID, Body: "c1"})
	db.Create(&drivertest.TestComment{ParentID: parent.ID, Body: "c2"})
	db.Create(&drivertest.TestComment{ParentID: parent.ID, Body: "c3"})

	d := gormdriver.NewGormDriver[drivertest.TestModelWithHasMany](db)

	// Use RelCol with explicit "Comments" - no dot in the column key.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithHasMany](
			drivertest.Col[drivertest.TestModelWithHasMany]("Name"),
			drivertest.RelCol[drivertest.TestModelWithHasMany]("Name", "Comments"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Fatalf("expected 1 row, got %d", res.Count)
	}
	if len(res.Rows[0].Model.Comments) != 3 {
		t.Errorf("expected 3 comments, got %d (RelCol HasMany preload failed)",
			len(res.Rows[0].Model.Comments))
	}
}

// -----------------------------------------------------------------------
// ManyToMany relationship preloading
// -----------------------------------------------------------------------

func TestGormDriver_ManyToMany_PreloadedViaFindByID(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t,
		&drivertest.TestModelWithTags{},
		&drivertest.TestTag{},
	)

	// GORM auto-creates the join table from the many2many tag.
	item := &drivertest.TestModelWithTags{
		Name: "TaggedItem",
		Tags: []drivertest.TestTag{
			{Name: "go"},
			{Name: "htmx"},
		},
	}
	if err := db.Create(item).Error; err != nil {
		t.Fatalf("Create: %v", err)
	}

	d := gormdriver.NewGormDriver[drivertest.TestModelWithTags](db)

	// ManyToMany slice fields cannot be used as flat column keys in
	// ListQuery (Tags.Name has no single scalar value), so we verify
	// preloading through FindByID with an explicit preload.
	found, err := d.FindByID(context.Background(), fmt.Sprint(item.ID), "Tags")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if len(found.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d (ManyToMany not preloaded?)",
			len(found.Tags))
	}
}

func TestGormDriver_ManyToMany_PreloadedViaRelCol(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t,
		&drivertest.TestModelWithTags{},
		&drivertest.TestTag{},
	)

	item := &drivertest.TestModelWithTags{
		Name: "ExplicitTagItem",
		Tags: []drivertest.TestTag{
			{Name: "alpha"},
			{Name: "beta"},
			{Name: "gamma"},
		},
	}
	db.Create(item)

	d := gormdriver.NewGormDriver[drivertest.TestModelWithTags](db)

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithTags](
			drivertest.Col[drivertest.TestModelWithTags]("Name"),
			drivertest.RelCol[drivertest.TestModelWithTags]("Name", "Tags"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Fatalf("expected 1 row, got %d", res.Count)
	}
	if len(res.Rows[0].Model.Tags) != 3 {
		t.Errorf("expected 3 tags, got %d (RelCol ManyToMany preload failed)",
			len(res.Rows[0].Model.Tags))
	}
}

// -----------------------------------------------------------------------
// FindByID with HasMany and ManyToMany preload
// -----------------------------------------------------------------------

func TestGormDriver_FindByID_HasMany_WithPreload(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestModelWithHasMany{}, &drivertest.TestComment{})

	parent := &drivertest.TestModelWithHasMany{Name: "FindParent"}
	db.Create(parent)
	db.Create(&drivertest.TestComment{ParentID: parent.ID, Body: "fb1"})
	db.Create(&drivertest.TestComment{ParentID: parent.ID, Body: "fb2"})

	d := gormdriver.NewGormDriver[drivertest.TestModelWithHasMany](db)

	found, err := d.FindByID(context.Background(), fmt.Sprint(parent.ID), "Comments")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if len(found.Comments) != 2 {
		t.Errorf("expected 2 comments, got %d", len(found.Comments))
	}
}

func TestGormDriver_FindByID_ManyToMany_WithPreload(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t,
		&drivertest.TestModelWithTags{},
		&drivertest.TestTag{},
	)

	item := &drivertest.TestModelWithTags{
		Name: "FindTagged",
		Tags: []drivertest.TestTag{{Name: "t1"}, {Name: "t2"}},
	}
	db.Create(item)

	d := gormdriver.NewGormDriver[drivertest.TestModelWithTags](db)

	found, err := d.FindByID(context.Background(), fmt.Sprint(item.ID), "Tags")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if len(found.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(found.Tags))
	}
}

// -----------------------------------------------------------------------
// GlobalQuery combined with relationship preloading
// -----------------------------------------------------------------------

func TestGormDriver_GlobalQuery_WithRelationshipPreload(t *testing.T) {
	t.Parallel()
	db := newSQLiteDB(t, &drivertest.TestUser{}, &drivertest.TestModelWithUser{})

	u1 := &drivertest.TestUser{Name: "Visible"}
	u2 := &drivertest.TestUser{Name: "Hidden"}
	db.Create(u1)
	db.Create(u2)
	db.Create(&drivertest.TestModelWithUser{Title: "Show", UserID: u1.ID})
	db.Create(&drivertest.TestModelWithUser{Title: "Hide", UserID: u2.ID})

	d := gormdriver.NewGormDriver[drivertest.TestModelWithUser](db)
	d = d.WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Where("title = ?", "Show")
	})

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithUser](
			drivertest.Col[drivertest.TestModelWithUser]("Title"),
			drivertest.Col[drivertest.TestModelWithUser]("User.Name"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Fatalf("expected 1 row after GlobalQuery filter, got %d", res.Count)
	}
	if res.Rows[0].Model.User.Name != "Visible" {
		t.Errorf("User.Name: expected %q, got %q",
			"Visible", res.Rows[0].Model.User.Name)
	}
}

// openPostgresDB connects to Postgres using dsn and fails the test on error.
func openPostgresDB(t *testing.T, dsn string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(pgdriver.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("connect to Postgres (%s): %v", dsn, err)
	}
	return db
}

// -----------------------------------------------------------------------
// String-primary-key model (SlugModel)
//
// These tests prove that the GORM driver works correctly when the model's
// primary key is a string (slug, UUID, etc.) rather than an auto-increment
// uint. The array driver does not support string PKs, so this suite is
// intentionally gormdriver-only.
// -----------------------------------------------------------------------

func newSlugDriver(t *testing.T) *gormdriver.GormDriver[drivertest.SlugModel] {
	t.Helper()
	db := newSQLiteDB(t, &drivertest.SlugModel{})
	return gormdriver.NewGormDriver[drivertest.SlugModel](db)
}

func TestGormDriver_StringPK_Create_and_FindByID(t *testing.T) {
	t.Parallel()
	d := newSlugDriver(t)

	item := &drivertest.SlugModel{ID: "hello-world", Title: "Hello", Views: 10}
	created, err := d.Create(context.Background(), item)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created[0].ID != "hello-world" {
		t.Errorf("ID: expected %q, got %q", "hello-world", created[0].ID)
	}

	found, err := d.FindByID(context.Background(), "hello-world")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if found.Title != "Hello" {
		t.Errorf("Title: expected %q, got %q", "Hello", found.Title)
	}
	if found.Views != 10 {
		t.Errorf("Views: expected 10, got %d", found.Views)
	}
}

func TestGormDriver_StringPK_FindByID_NotFound(t *testing.T) {
	t.Parallel()
	d := newSlugDriver(t)

	_, err := d.FindByID(context.Background(), "nonexistent-slug")
	if err == nil {
		t.Error("expected error for nonexistent string PK, got nil")
	}
}

func TestGormDriver_StringPK_Update(t *testing.T) {
	t.Parallel()
	d := newSlugDriver(t)

	item := &drivertest.SlugModel{ID: "update-me", Title: "Before", Views: 1}
	if _, err := d.Create(context.Background(), item); err != nil {
		t.Fatalf("Create: %v", err)
	}

	item.Title = "After"
	item.Views = 99
	updated, err := d.Update(context.Background(), item)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated[0].Title != "After" {
		t.Errorf("Title: expected %q, got %q", "After", updated[0].Title)
	}
	if updated[0].Views != 99 {
		t.Errorf("Views: expected 99, got %d", updated[0].Views)
	}

	// Confirm the change persisted.
	found, err := d.FindByID(context.Background(), "update-me")
	if err != nil {
		t.Fatalf("FindByID after Update: %v", err)
	}
	if found.Title != "After" {
		t.Errorf("post-Update FindByID Title: expected %q, got %q", "After", found.Title)
	}
}

func TestGormDriver_StringPK_Update_BulkVariadic(t *testing.T) {
	t.Parallel()
	d := newSlugDriver(t)

	a := &drivertest.SlugModel{ID: "slug-a", Title: "A", Views: 1}
	b := &drivertest.SlugModel{ID: "slug-b", Title: "B", Views: 2}
	if _, err := d.Create(context.Background(), a, b); err != nil {
		t.Fatalf("Create: %v", err)
	}

	a.Title = "A Updated"
	b.Title = "B Updated"
	updated, err := d.Update(context.Background(), a, b)
	if err != nil {
		t.Fatalf("Update (bulk): %v", err)
	}
	if updated[0].Title != "A Updated" || updated[1].Title != "B Updated" {
		t.Errorf("bulk string-PK Update failed: got %q, %q", updated[0].Title, updated[1].Title)
	}
}

func TestGormDriver_StringPK_Delete(t *testing.T) {
	t.Parallel()
	d := newSlugDriver(t)

	item := &drivertest.SlugModel{ID: "delete-me", Title: "Delete", Views: 0}
	if _, err := d.Create(context.Background(), item); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := d.Delete(context.Background(), item); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := d.FindByID(context.Background(), "delete-me"); err == nil {
		t.Error("expected error after Delete - record still retrievable")
	}
}

func TestGormDriver_StringPK_Upsert(t *testing.T) {
	t.Parallel()
	d := newSlugDriver(t)

	// Insert via Upsert.
	first := &drivertest.SlugModel{ID: "upsert-slug", Title: "Original", Views: 1}
	if _, err := d.Upsert(context.Background(), first); err != nil {
		t.Fatalf("Upsert (insert): %v", err)
	}

	// Upsert again with same ID - must update.
	second := &drivertest.SlugModel{ID: "upsert-slug", Title: "Updated", Views: 42}
	result, err := d.Upsert(context.Background(), second)
	if err != nil {
		t.Fatalf("Upsert (update): %v", err)
	}
	if result[0].Title != "Updated" {
		t.Errorf("Title: expected %q after Upsert update, got %q", "Updated", result[0].Title)
	}

	found, err := d.FindByID(context.Background(), "upsert-slug")
	if err != nil {
		t.Fatalf("FindByID after Upsert: %v", err)
	}
	if found.Views != 42 {
		t.Errorf("Views: expected 42, got %d", found.Views)
	}
}

func TestGormDriver_StringPK_ListQuery(t *testing.T) {
	t.Parallel()
	d := newSlugDriver(t)

	seeds := []*drivertest.SlugModel{
		{ID: "lq-alpha", Title: "Alpha", Views: 30},
		{ID: "lq-beta", Title: "Beta", Views: 20},
		{ID: "lq-gamma", Title: "Gamma", Views: 10},
	}
	if _, err := d.Create(context.Background(), seeds...); err != nil {
		t.Fatalf("Create: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.SlugModel](
			drivertest.Col[drivertest.SlugModel]("Title"),
			drivertest.Col[drivertest.SlugModel]("Views"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 3 {
		t.Errorf("expected count 3, got %d", res.Count)
	}
}

// setupPostgresSchema drops and recreates the test_models table for a clean
// state, then registers cleanup to drop it again afterwards.
func setupPostgresSchema(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.Exec("DROP TABLE IF EXISTS test_models").Error; err != nil {
		t.Fatalf("drop table: %v", err)
	}
	if err := db.AutoMigrate(&drivertest.TestModel{}); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}
	t.Cleanup(func() {
		db.Exec("DROP TABLE IF EXISTS test_models")
	})
}
