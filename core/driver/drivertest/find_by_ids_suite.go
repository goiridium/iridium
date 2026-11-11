package drivertest

import (
	"context"
	"fmt"
	"testing"

	"github.com/goiridium/iridium/core/driver"
)

// runFindByIDs holds a driver's FindByIDs (driver.IFindByIDs) to its
// contract: the records among the keys that exist within the scope, each
// once, in the order asked; a key outside the scope, a missing key and a key
// the ID type can't hold are left out.
func runFindByIDs(t *testing.T, factory ScopedDriverFactory) {
	t.Parallel()
	scoped, all := factory(t)
	many, ok := scoped.(driver.IFindByIDs[TestModel])
	if !ok {
		t.Skipf("%T has no FindByIDs", scoped)
	}
	if _, own := driver.FindByIDsOf(scoped); !own {
		t.Fatalf("%T: FindByIDsOf does not take FindByIDs as the driver's own; LookupDriver returns %T", scoped, many.LookupDriver())
	}
	inScope, outOfScope := seedScope(t, all)
	first, third := fmt.Sprint(inScope[0].ID), fmt.Sprint(inScope[2].ID)
	found, err := many.FindByIDs(context.Background(),
		[]string{third, "999999", fmt.Sprint(outOfScope.ID), first, first, "not-an-id"})
	if err != nil {
		t.Fatalf("FindByIDs: %v", err)
	}
	got := make([]string, len(found))
	for i, record := range found {
		got[i] = fmt.Sprint(record.ID)
	}
	if want := []string{third, first}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("FindByIDs found %v, want %v (in scope, each once, in the order asked)", got, want)
	}

	none, err := many.FindByIDs(context.Background(), nil)
	if err != nil || len(none) != 0 {
		t.Fatalf("FindByIDs of no keys: %v, %v; want none", none, err)
	}
}
