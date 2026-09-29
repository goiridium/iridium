package drivertest

import (
	"context"
	"slices"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
)

// runQueryFields holds both drivers to the same default filter, search and
// sort on a field whose column name differs from its Go name.
func runQueryFields(t *testing.T, factory DriverFactory) {
	t.Run("filter/multi_word_field", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedCountries(t, d)
		names := queryNames(t, d, driver.Query{
			Filters: []driver.Filter{{Name: "CountryCode", Values: []string{"FR", "IT"}}},
			Sorts:   []driver.Sort{{Field: "Name", Direction: driver.Ascending}},
		})
		assertNames(t, names, "Paris", "Rome")
	})

	t.Run("search/multi_word_field", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedCountries(t, d)
		names := queryNames(t, d, driver.Query{
			Search: driver.Search{Value: "fr", Fields: []string{"Name", "CountryCode"}},
		})
		assertNames(t, names, "Paris")
	})

	t.Run("sort/multi_word_field", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedCountries(t, d)
		names := queryNames(t, d, driver.Query{
			Sorts: []driver.Sort{
				{Field: "CountryCode", Direction: driver.Descending},
				{Field: "Name", Direction: driver.Ascending},
			},
		})
		assertNames(t, names, "Rome", "Paris", "Berlin", "Munich")
	})
}

// seedCountries inserts four records whose CountryCode values share no
// substring with each other.
func seedCountries(t *testing.T, d driver.IDriver[TestModel]) {
	t.Helper()
	_, err := d.Create(context.Background(),
		&TestModel{Name: "Berlin", Status: "open", CountryCode: "DE"},
		&TestModel{Name: "Paris", Status: "open", CountryCode: "FR"},
		&TestModel{Name: "Munich", Status: "closed", CountryCode: "DE"},
		&TestModel{Name: "Rome", Status: "closed", CountryCode: "IT"},
	)
	if err != nil {
		t.Fatalf("seed Create: %v", err)
	}
}

// queryNames runs q (with room for every seeded row) and returns the names of
// the records it returns, in order.
func queryNames(t *testing.T, d driver.IDriver[TestModel], q driver.Query) []string {
	t.Helper()
	if q.Limit == 0 {
		q.Limit = 100
	}
	page, err := d.Query(context.Background(), q)
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	names := make([]string, 0, len(page.Models))
	for _, model := range page.Models {
		names = append(names, model.Name)
	}
	if int64(len(names)) != page.Total {
		t.Fatalf("Query returned %d rows but a total of %d", len(names), page.Total)
	}
	return names
}

func assertNames(t *testing.T, got []string, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got rows %q, want %q", got, want)
	}
}
