package drivertest

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
)

// runWritesStayInScope holds a scoped driver's updates to its scope, as its
// reads and deletes are: a record outside it is not found, and is left as it
// was.
func runWritesStayInScope(t *testing.T, factory ScopedDriverFactory) {
	t.Run("Update/outside_the_scope_is_not_found", func(t *testing.T) {
		t.Parallel()
		scoped, all := factory(t)
		_, outOfScope := seedScope(t, all)
		_, err := scoped.Update(context.Background(), &TestModel{ID: outOfScope.ID, Name: "overwritten", Status: ScopeStatus})
		if !errors.Is(err, driver.ErrNotFound) {
			t.Errorf("Update of a record outside the scope: error %v, want driver.ErrNotFound", err)
		}
		assertUnchanged(t, all, outOfScope)
	})
}

func assertUnchanged(t *testing.T, all driver.IDriver[TestModel], record *TestModel) {
	t.Helper()
	found, err := all.FindByID(context.Background(), fmt.Sprint(record.ID))
	if err != nil {
		t.Fatalf("the record outside the scope is gone: %v", err)
	}
	if found.Name != record.Name || found.Status != record.Status {
		t.Fatalf("the record outside the scope was changed to %q/%q", found.Name, found.Status)
	}
}
