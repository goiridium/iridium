package drivertest

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"github.com/goiridium/iridium/core/driver"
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

// runDefaultFilters holds both drivers to the default filter contract
// (driver.Filter): a row matches when its field equals one of the values,
// compared in the field's type, and a field the default can't compare is an
// error rather than a filter that is silently left out.
func runDefaultFilters(t *testing.T, factory DriverFactory) {
	seed := func(t *testing.T, d driver.IDriver[TestModel]) {
		t.Helper()
		_, err := d.Create(context.Background(),
			&TestModel{Name: "a", Status: "active", Score: 10, Active: true, Nickname: sql.NullString{String: "x", Valid: true}},
			&TestModel{Name: "b", Status: "inactive", Score: 100},
			&TestModel{Name: "c", Status: "archived", Score: 110, Active: true, Nickname: sql.NullString{String: "xy", Valid: true}},
			&TestModel{Name: "d", Status: "Active", Score: 1},
		)
		if err != nil {
			t.Fatalf("seed Create: %v", err)
		}
	}
	for _, tc := range []struct {
		name   string
		filter driver.Filter
		want   []string
	}{
		// A select filter's option is not a substring to look for.
		{"text/exact_value", driver.Filter{Name: "Status", Values: []string{"active"}}, []string{"a"}},
		{"text/any_of_several_values", driver.Filter{Name: "Status", Values: []string{"active", "archived"}}, []string{"a", "c"}},
		{"text/part_of_a_value_matches_nothing", driver.Filter{Name: "Status", Values: []string{"act"}}, nil},
		{"text/case_sensitive", driver.Filter{Name: "Status", Values: []string{"ACTIVE"}}, nil},
		{"number/equal_value", driver.Filter{Name: "Score", Values: []string{"10"}}, []string{"a"}},
		{"number/value_that_is_not_a_number", driver.Filter{Name: "Score", Values: []string{"ten"}}, nil},
		// A switch filter sends "true".
		{"bool/true", driver.Filter{Name: "Active", Values: []string{"true"}}, []string{"a", "c"}},
		{"bool/false", driver.Filter{Name: "Active", Values: []string{"false"}}, []string{"b", "d"}},
		// A driver.Valuer field compares the value it stores; NULL matches nothing.
		{"valuer/stored_value", driver.Filter{Name: "Nickname", Values: []string{"x"}}, []string{"a"}},
		{"valuer/not_the_go_value", driver.Filter{Name: "Nickname", Values: []string{"{x true}"}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := factory(t)
			seed(t, d)
			names := queryNames(t, d, driver.Query{
				Filters: []driver.Filter{tc.filter},
				Sorts:   []driver.Sort{{Field: "Name", Direction: driver.Ascending}},
			})
			assertNames(t, names, tc.want...)
		})
	}

	// A search reads a driver.Valuer field's stored value too, not the Go
	// value printed ("{x true}").
	for _, tc := range []struct {
		name  string
		value string
		want  []string
	}{
		{"valuer/search_stored_value", "x", []string{"a", "c"}},
		{"valuer/search_not_the_go_value", "true", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := factory(t)
			seed(t, d)
			names := queryNames(t, d, driver.Query{
				Search: driver.Search{Value: tc.value, Fields: []string{"Nickname"}},
				Sorts:  []driver.Sort{{Field: "Name", Direction: driver.Ascending}},
			})
			assertNames(t, names, tc.want...)
		})
	}

	for _, tc := range []struct {
		name   string
		filter driver.Filter
	}{
		{"refused/unknown_field", driver.Filter{Name: "NoSuchField", Values: []string{"x"}}},
		// A time filter sends the picker's text ("2026-09-25", or a range),
		// which equality can't answer; it needs a custom filter.
		{"refused/time_field", driver.Filter{Name: "CreatedAt", Values: []string{"2026-09-25"}}},
		{"refused/nullable_time_field", driver.Filter{Name: "ArchivedAt", Values: []string{"2026-09-25"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := factory(t)
			seed(t, d)
			page, err := d.Query(context.Background(), driver.Query{Filters: []driver.Filter{tc.filter}, Limit: 100})
			if err == nil {
				t.Fatalf("filter on %s was not refused: %d rows", tc.filter.Name, len(page.Models))
			}
		})
	}
}

// runDefaultSearch holds both drivers to the default search: a record matches
// when a search field contains the typed text, ignoring case, with no
// character of it read as a wildcard.
func runDefaultSearch(t *testing.T, factory DriverFactory) {
	seed := func(t *testing.T, d driver.IDriver[TestModel]) {
		t.Helper()
		_, err := d.Create(context.Background(),
			&TestModel{Name: "100% cotton", Score: 10},
			&TestModel{Name: "plain", Score: 100},
			&TestModel{Name: "a_b", Score: 5},
			&TestModel{Name: "axb", Score: 7},
		)
		if err != nil {
			t.Fatalf("seed Create: %v", err)
		}
	}
	for _, tc := range []struct {
		name   string
		value  string
		fields []string
		want   []string
	}{
		{"percent_is_literal", "%", []string{"Name"}, []string{"100% cotton"}},
		{"underscore_is_literal", "_", []string{"Name"}, []string{"a_b"}},
		{"underscore_inside_a_value", "a_b", []string{"Name"}, []string{"a_b"}},
		{"escape_like_text_is_literal", "!", []string{"Name"}, nil},
		{"ignores_case", "PLAIN", []string{"Name"}, []string{"plain"}},
		{"number_field", "10", []string{"Score"}, []string{"100% cotton", "plain"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := factory(t)
			seed(t, d)
			names := queryNames(t, d, driver.Query{
				Search: driver.Search{Value: tc.value, Fields: tc.fields},
				Sorts:  []driver.Sort{{Field: "Name", Direction: driver.Ascending}},
			})
			assertNames(t, names, tc.want...)
		})
	}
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
