package drivertest

import (
	"context"
	"fmt"
	"testing"

	"github.com/goiridium/iridium/core/driver"
)

// ScopeStatus is the Status of the records a ScopedDriverFactory's scoped
// driver sees.
const ScopeStatus = "in-scope"

// ScopedDriverFactory returns two drivers over one fresh, empty store: scoped
// sees only records whose Status is ScopeStatus (the driver's global query,
// as an app scopes a driver to a tenant), and all sees every record.
type ScopedDriverFactory func(t *testing.T) (scoped driver.IDriver[TestModel], all driver.IDriver[TestModel])

// RunScopedSuite holds a scoped driver to the same delete contract as an
// unscoped one: a delete that names no record deletes nothing, whatever the
// scope matches. It also keeps the driver's writes and, when it has one, its
// FindByIDs (driver.IFindByIDs) to its scope.
func RunScopedSuite(t *testing.T, factory ScopedDriverFactory) {
	t.Helper()
	t.Run("DeleteWithoutKeys", func(t *testing.T) {
		runDeleteWithoutKeys(t, factory)
	})
	t.Run("WritesStayInScope", func(t *testing.T) {
		runWritesStayInScope(t, factory)
	})
	t.Run("FindByIDs", func(t *testing.T) {
		runFindByIDs(t, factory)
	})
	t.Run("Delete/stays_in_scope", func(t *testing.T) {
		t.Parallel()
		scoped, all := factory(t)
		inScope, outOfScope := seedScope(t, all)
		if err := scoped.Delete(context.Background(), inScope[0]); err != nil {
			t.Fatalf("Delete in scope: %v", err)
		}
		_ = scoped.Delete(context.Background(), outOfScope)
		if got := countRecords(t, all); got != 3 {
			t.Fatalf("expected 3 records after deleting one in scope, got %d", got)
		}
		if _, err := all.FindByID(context.Background(), fmt.Sprint(outOfScope.ID)); err != nil {
			t.Fatalf("a record outside the scope was deleted: %v", err)
		}
	})
}

// runDeleteWithoutKeys checks that Delete with no models, only nil models, or
// a model without an ID returns an error and deletes nothing, and that a model
// without an ID stops the other models in the call from being deleted too.
func runDeleteWithoutKeys(t *testing.T, factory ScopedDriverFactory) {
	cases := map[string]func(created []*TestModel) []*TestModel{
		"no models":             func([]*TestModel) []*TestModel { return nil },
		"only nil models":       func([]*TestModel) []*TestModel { return []*TestModel{nil} },
		"a model without an ID": func([]*TestModel) []*TestModel { return []*TestModel{{Name: "unsaved", Status: ScopeStatus}} },
		"a saved model and one without an ID": func(created []*TestModel) []*TestModel {
			return []*TestModel{created[0], {Name: "unsaved", Status: ScopeStatus}}
		},
	}
	for name, models := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d, all := factory(t)
			created, _ := seedScope(t, all)
			if err := d.Delete(context.Background(), models(created)...); err == nil {
				t.Error("expected an error from a delete that names no record")
			}
			if got := countRecords(t, all); got != 4 {
				t.Fatalf("delete of %s removed %d of 4 records", name, 4-got)
			}
		})
	}
}

// seedScope creates three records in the scope and one outside it.
func seedScope(t *testing.T, all driver.IDriver[TestModel]) (inScope []*TestModel, outOfScope *TestModel) {
	t.Helper()
	created, err := all.Create(context.Background(),
		&TestModel{Name: "first", Status: ScopeStatus},
		&TestModel{Name: "second", Status: ScopeStatus},
		&TestModel{Name: "third", Status: ScopeStatus},
		&TestModel{Name: "elsewhere", Status: "out-of-scope"},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	return created[:3], created[3]
}

func countRecords(t *testing.T, d driver.IDriver[TestModel]) int64 {
	t.Helper()
	page, err := d.Query(context.Background(), driver.Query{Limit: 100})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	return page.Total
}
