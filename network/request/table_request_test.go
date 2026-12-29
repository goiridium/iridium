package request_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/network/request"
)

func makeReq(query string) *httptest.ResponseRecorder {
	_ = httptest.NewRecorder()
	return nil
}

// helper: build a GET request with the given query string
func newReq(query string) *httptest.ResponseRecorder {
	_ = query
	return nil
}

// -----------------------------------------------------------------------
// NewTableRequest - defaults
// -----------------------------------------------------------------------

func TestNewTableRequest_Defaults(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest("GET", "/table", nil)
	tr := request.NewTableRequest(r)

	if tr.Page != 1 {
		t.Errorf("default Page: got %d, want 1", tr.Page)
	}
	if tr.PerPage != 10 {
		t.Errorf("default PerPage: got %d, want 10", tr.PerPage)
	}
	if len(tr.Filters) != 0 {
		t.Errorf("default Filters: expected empty, got %v", tr.Filters)
	}
	if len(tr.Sort) != 0 {
		t.Errorf("default Sort: expected empty, got %v", tr.Sort)
	}
	if tr.Search != "" {
		t.Errorf("default Search: got %q, want empty", tr.Search)
	}
}

func TestTableRequestHelpers(t *testing.T) {
	t.Parallel()
	tr := request.TableRequest{
		Filters: []request.TableFilter{
			{Name: "Date", Values: []string{"today"}},
			{Name: "Status", Values: []string{"open", "pending"}, Multiple: true},
		},
		Sort: []request.TableSort{
			{Column: "CreatedAt", Direction: enum.SortDirectionDescending},
			{Column: "Name", Direction: enum.SortDirectionAscending},
		},
	}

	t.Run("filter lookup", func(t *testing.T) {
		t.Parallel()
		filter, ok := tr.Filter("Date")
		if !ok {
			t.Fatal("expected Date filter to be found")
		}
		if filter.Get() != "today" {
			t.Fatalf("expected Date filter value today, got %q", filter.Get())
		}
		if _, ok := tr.Filter("Missing"); ok {
			t.Fatal("expected missing filter lookup to return false")
		}
	})

	t.Run("filter value helpers", func(t *testing.T) {
		t.Parallel()
		value, ok := tr.FilterValue("Date")
		if !ok || value != "today" {
			t.Fatalf("expected Date filter value today, got value=%q ok=%t", value, ok)
		}
		values, ok := tr.FilterValues("Status")
		if !ok || !reflect.DeepEqual(values, []string{"open", "pending"}) {
			t.Fatalf("expected Status filter values, got values=%v ok=%t", values, ok)
		}
		values[0] = "closed"
		if tr.Filters[1].Values[0] != "open" {
			t.Fatal("FilterValues should return a copy")
		}
		if _, ok := tr.FilterValue("Missing"); ok {
			t.Fatal("expected missing filter value lookup to return false")
		}
	})

	t.Run("sort lookup", func(t *testing.T) {
		t.Parallel()
		sort, ok := tr.SortFor("Name")
		if !ok {
			t.Fatal("expected Name sort to be found")
		}
		if sort.Direction != enum.SortDirectionAscending {
			t.Fatalf("expected Name sort ascending, got %s", sort.Direction)
		}
		if !tr.IsSortedBy("CreatedAt") {
			t.Fatal("expected CreatedAt to report sorted")
		}
		if _, ok := tr.SortFor("Missing"); ok {
			t.Fatal("expected missing sort lookup to return false")
		}
		if tr.IsSortedBy("Missing") {
			t.Fatal("expected missing sort to report unsorted")
		}
	})
}

// -----------------------------------------------------------------------
// NewTableRequest - pagination
// -----------------------------------------------------------------------

func TestNewTableRequest_Pagination(t *testing.T) {
	t.Parallel()

	t.Run("page and per_page parsed", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?page=3&per_page=25", nil)
		tr := request.NewTableRequest(r)
		if tr.Page != 3 {
			t.Errorf("Page: got %d, want 3", tr.Page)
		}
		if tr.PerPage != 25 {
			t.Errorf("PerPage: got %d, want 25", tr.PerPage)
		}
	})

	t.Run("invalid page falls back to default", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?page=abc", nil)
		tr := request.NewTableRequest(r)
		if tr.Page != 1 {
			t.Errorf("Page: got %d, want 1 for invalid input", tr.Page)
		}
	})

	t.Run("invalid per_page falls back to default", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?per_page=xyz", nil)
		tr := request.NewTableRequest(r)
		if tr.PerPage != 10 {
			t.Errorf("PerPage: got %d, want 10 for invalid input", tr.PerPage)
		}
	})

	t.Run("page 1 explicitly set", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?page=1", nil)
		tr := request.NewTableRequest(r)
		if tr.Page != 1 {
			t.Errorf("Page: got %d, want 1", tr.Page)
		}
	})
}

// -----------------------------------------------------------------------
// NewTableRequest - search
// -----------------------------------------------------------------------

func TestNewTableRequest_Search(t *testing.T) {
	t.Parallel()

	t.Run("search param captured", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?search=hello+world", nil)
		tr := request.NewTableRequest(r)
		if tr.Search != "hello world" {
			t.Errorf("Search: got %q, want 'hello world'", tr.Search)
		}
	})

	t.Run("empty search returns empty string", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?search=", nil)
		tr := request.NewTableRequest(r)
		if tr.Search != "" {
			t.Errorf("Search: got %q, want empty", tr.Search)
		}
	})

	// Text pasted into the search box often carries spaces around it, and
	// " Ada " found nothing where "Ada" matched; a search of only spaces
	// emptied the table.
	t.Run("search matched without the spaces around it", func(t *testing.T) {
		t.Parallel()
		for raw, want := range map[string]string{"+Ada+": "Ada", "%09Ada+Lovelace%20": "Ada Lovelace", "+++": ""} {
			r := httptest.NewRequest("GET", "/table?search="+raw, nil)
			if got := request.NewTableRequest(r).Search; got != want {
				t.Errorf("search=%s: got %q, want %q", raw, got, want)
			}
		}
		if got := request.NormalizeTableRequest(request.TableRequest{Search: " Ada "}).Search; got != "Ada" {
			t.Errorf("a saved state's search: got %q, want %q", got, "Ada")
		}
	})

	// Postgres refuses a NUL and text that isn't UTF-8. A link can carry either,
	// in a search, a filter or a sort.
	t.Run("text every database takes", func(t *testing.T) {
		t.Parallel()
		want := request.TableRequest{
			Page: 1, PerPage: 10, Search: "ab",
			Filters:       []request.TableFilter{{Name: "tags", Values: []string{"x", "\uFFFD"}, Multiple: true}},
			Sort:          []request.TableSort{{Column: "name", Direction: enum.SortDirectionAscending}},
			HiddenColumns: []string{"a"}, HiddenColumnsSet: true,
			ColumnOrder: []string{"\uFFFDb"},
		}
		r := httptest.NewRequest("GET", "/table?search=a%00b&filter[ta%00gs]=[%22x%5Cu0000%22,%22%5Cu0000%22,%22%FF%22]&sort[na%00me]=asc"+
			"&hidden_cols=a%00&col_order=%FF%FEb", nil)
		if got := request.NewTableRequest(r); !reflect.DeepEqual(got, want) {
			t.Errorf("a link's state: got %#v, want %#v", got, want)
		}
		stored := request.NormalizeTableRequest(request.TableRequest{
			Page: 1, PerPage: 10, Search: "a\x00b",
			Filters:       []request.TableFilter{{Name: "ta\x00gs", Values: []string{"x\x00", "\xFF"}, Multiple: true}},
			Sort:          []request.TableSort{{Column: "na\x00me", Direction: enum.SortDirectionAscending}},
			HiddenColumns: []string{"a\x00"}, HiddenColumnsSet: true,
			ColumnOrder: []string{"\xFF\xFEb"},
		})
		if !reflect.DeepEqual(stored, want) {
			t.Errorf("a stored state: got %#v, want %#v", stored, want)
		}
	})

	t.Run("search clamped at MaxLength", func(t *testing.T) {
		t.Parallel()
		long := strings.Repeat("a", request.MaxLength+50)
		r := httptest.NewRequest("GET", "/table?search="+long, nil)
		tr := request.NewTableRequest(r)
		if len(tr.Search) > request.MaxLength {
			t.Errorf("Search not clamped: length %d > MaxLength %d", len(tr.Search), request.MaxLength)
		}
	})
}

// -----------------------------------------------------------------------
// NewTableRequest - filters
// -----------------------------------------------------------------------

func TestNewTableRequest_Filters(t *testing.T) {
	t.Parallel()

	t.Run("single filter parsed", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?filter[status]=active", nil)
		tr := request.NewTableRequest(r)
		if len(tr.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(tr.Filters))
		}
		if tr.Filters[0].Name != "status" {
			t.Errorf("filter Name: got %q, want 'status'", tr.Filters[0].Name)
		}
		if tr.Filters[0].Get() != "active" {
			t.Errorf("filter value: got %q, want 'active'", tr.Filters[0].Get())
		}
	})

	t.Run("multiple filter values preserve commas", func(t *testing.T) {
		t.Parallel()
		query := url.Values{
			"filter[region]": {`["Toronto, Ontario","Montréal"]`},
		}
		r := httptest.NewRequest("GET", "/table?"+query.Encode(), nil)
		tr := request.NewTableRequest(r)

		if len(tr.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(tr.Filters))
		}
		if !tr.Filters[0].Multiple {
			t.Fatal("expected filter to retain multiple-value cardinality")
		}
		if !reflect.DeepEqual(tr.Filters[0].Values, []string{"Toronto, Ontario", "Montréal"}) {
			t.Errorf("filter Values: got %v", tr.Filters[0].Values)
		}
	})

	t.Run("multiple filters parsed", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?filter[status]=active&filter[type]=admin", nil)
		tr := request.NewTableRequest(r)
		if len(tr.Filters) != 2 {
			t.Fatalf("expected 2 filters, got %d: %v", len(tr.Filters), tr.Filters)
		}
	})

	t.Run("non-filter params ignored", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?page=2&search=foo", nil)
		tr := request.NewTableRequest(r)
		if len(tr.Filters) != 0 {
			t.Errorf("expected no filters, got %v", tr.Filters)
		}
	})

	t.Run("empty filter values are skipped", func(t *testing.T) {
		t.Parallel()
		queries := []string{
			"/table?filter[title]=",
			"/table?filter[title]=[]",
			"/table?" + url.Values{"filter[title]": {`["",""]`}}.Encode(),
		}
		for _, query := range queries {
			tr := request.NewTableRequest(httptest.NewRequest("GET", query, nil))
			if len(tr.Filters) != 0 {
				t.Errorf("query %q: expected no filters, got %v", query, tr.Filters)
			}
		}
	})

	t.Run("mixed empty and populated values keep only the populated ones", func(t *testing.T) {
		t.Parallel()
		query := url.Values{"filter[title]": {`["","foo",""]`}}.Encode()
		r := httptest.NewRequest("GET", "/table?"+query, nil)
		tr := request.NewTableRequest(r)
		if len(tr.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(tr.Filters))
		}
		if !reflect.DeepEqual(tr.Filters[0].Values, []string{"foo"}) {
			t.Errorf("filter Values: got %v, want [foo]", tr.Filters[0].Values)
		}
	})

	t.Run("filter key clamped at MaxLength", func(t *testing.T) {
		t.Parallel()
		longKey := strings.Repeat("x", request.MaxLength+10)
		r := httptest.NewRequest("GET", fmt.Sprintf("/table?filter[%s]=val", longKey), nil)
		tr := request.NewTableRequest(r)
		// The clamped key won't match filter[ prefix correctly - so it may be 0 or 1 filter
		// Just verify it doesn't panic and filter keys are bounded
		for _, f := range tr.Filters {
			if len(f.Name) > request.MaxLength {
				t.Errorf("filter name exceeds MaxLength: len=%d", len(f.Name))
			}
		}
	})

	// A multiple filter's JSON array was cut to MaxLength before it was
	// parsed. Thirty IDs add up to more than that: the cut array no longer
	// parsed, and its text became one value that matched nothing.
	t.Run("a multiple filter longer than MaxLength keeps every value", func(t *testing.T) {
		t.Parallel()
		values := make([]string, 30)
		for i := range values {
			values[i] = fmt.Sprintf("supplier-%02d", i)
		}
		raw, _ := json.Marshal(values)
		if len(raw) <= request.MaxLength {
			t.Fatalf("the array must be longer than MaxLength (%d bytes), is %d", request.MaxLength, len(raw))
		}
		query := url.Values{"filter[supplier]": {string(raw)}}.Encode()
		tr := request.NewTableRequest(httptest.NewRequest("GET", "/table?"+query, nil))
		if len(tr.Filters) != 1 || !tr.Filters[0].Multiple {
			t.Fatalf("expected one multiple filter, got %+v", tr.Filters)
		}
		if !reflect.DeepEqual(tr.Filters[0].Values, values) {
			t.Errorf("filter Values: got %d values %.60q..., want the %d sent", len(tr.Filters[0].Values), tr.Filters[0].Values, len(values))
		}
	})

	t.Run("each value of a multiple filter is clamped, and a hundred kept", func(t *testing.T) {
		t.Parallel()
		values := make([]string, 120)
		for i := range values {
			values[i] = fmt.Sprintf("%03d", i)
		}
		values[0] = strings.Repeat("x", request.MaxLength+10)
		raw, _ := json.Marshal(values)
		query := url.Values{"filter[id]": {string(raw)}}.Encode()
		tr := request.NewTableRequest(httptest.NewRequest("GET", "/table?"+query, nil))
		if len(tr.Filters) != 1 {
			t.Fatalf("expected one filter, got %+v", tr.Filters)
		}
		got := tr.Filters[0].Values
		if len(got) != 100 {
			t.Fatalf("expected the first 100 values, got %d", len(got))
		}
		if len(got[0]) != request.MaxLength || got[99] != "099" {
			t.Errorf("expected the first value cut to MaxLength and the hundredth kept, got %d bytes and %q", len(got[0]), got[99])
		}
	})
}

// -----------------------------------------------------------------------
// NewTableRequest - sort
// -----------------------------------------------------------------------

func TestNewTableRequest_Sort(t *testing.T) {
	t.Parallel()

	t.Run("ascending sort parsed", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?sort[name]=asc", nil)
		tr := request.NewTableRequest(r)
		if len(tr.Sort) != 1 {
			t.Fatalf("expected 1 sort, got %d", len(tr.Sort))
		}
		if tr.Sort[0].Column != "name" {
			t.Errorf("sort Column: got %q, want 'name'", tr.Sort[0].Column)
		}
		if tr.Sort[0].Direction != enum.SortDirectionAscending {
			t.Errorf("sort Direction: got %q, want 'asc'", tr.Sort[0].Direction)
		}
	})

	t.Run("descending sort parsed", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?sort[created_at]=desc", nil)
		tr := request.NewTableRequest(r)
		if len(tr.Sort) != 1 {
			t.Fatalf("expected 1 sort, got %d", len(tr.Sort))
		}
		if tr.Sort[0].Direction != enum.SortDirectionDescending {
			t.Errorf("sort Direction: got %q, want 'desc'", tr.Sort[0].Direction)
		}
	})

	t.Run("unknown direction yields SortDirectionNone", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?sort[name]=sideways", nil)
		tr := request.NewTableRequest(r)
		if len(tr.Sort) != 1 {
			t.Fatalf("expected 1 sort entry, got %d", len(tr.Sort))
		}
		if tr.Sort[0].Direction != enum.SortDirectionNone {
			t.Errorf("expected SortDirectionNone for unknown direction, got %q", tr.Sort[0].Direction)
		}
	})

	t.Run("multiple sort columns", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table?sort[name]=asc&sort[created_at]=desc", nil)
		tr := request.NewTableRequest(r)
		if len(tr.Sort) != 2 {
			t.Fatalf("expected 2 sort entries, got %d", len(tr.Sort))
		}
	})

	t.Run("no sort params yields empty slice", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/table", nil)
		tr := request.NewTableRequest(r)
		if len(tr.Sort) != 0 {
			t.Errorf("expected empty sort, got %v", tr.Sort)
		}
	})
}

func TestNewTableRequest_PreservesCompoundSortPriority(t *testing.T) {
	req := httptest.NewRequest("GET", "/?sort[Name]=asc&sort[Score]=desc&sort_order=Score,Name", nil)
	got := request.NewTableRequest(req)
	if len(got.Sort) != 2 {
		t.Fatalf("expected two sort entries, got %d", len(got.Sort))
	}
	if got.Sort[0].Column != "Score" || got.Sort[1].Column != "Name" {
		t.Fatalf("expected Score then Name, got %#v", got.Sort)
	}
}

func TestNewTableRequest_UsesStableSortPriorityFallback(t *testing.T) {
	req := httptest.NewRequest("GET", "/?sort[Zulu]=asc&sort[Alpha]=desc", nil)
	got := request.NewTableRequest(req)
	if len(got.Sort) != 2 || got.Sort[0].Column != "Alpha" || got.Sort[1].Column != "Zulu" {
		t.Fatalf("expected stable alphabetical fallback, got %#v", got.Sort)
	}
}

// -----------------------------------------------------------------------
// NewTableRequest - combined
// -----------------------------------------------------------------------

func TestNewTableRequest_Combined(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest("GET",
		"/table?page=2&per_page=20&search=test&filter[status]=active&sort[name]=asc",
		nil,
	)
	tr := request.NewTableRequest(r)

	if tr.Page != 2 {
		t.Errorf("Page: got %d, want 2", tr.Page)
	}
	if tr.PerPage != 20 {
		t.Errorf("PerPage: got %d, want 20", tr.PerPage)
	}
	if tr.Search != "test" {
		t.Errorf("Search: got %q, want 'test'", tr.Search)
	}
	if len(tr.Filters) != 1 {
		t.Errorf("Filters: expected 1, got %d", len(tr.Filters))
	}
	if len(tr.Sort) != 1 {
		t.Errorf("Sort: expected 1, got %d", len(tr.Sort))
	}
}

func TestHasTableStateForTable(t *testing.T) {
	tests := []struct {
		name string
		url  string
		feID string
		want bool
	}{
		{name: "data route state", url: "/table/data?feid=events&search=test", feID: "events", want: true},
		{name: "routing id only", url: "/table/data?feid=events", feID: "events", want: false},
		{name: "matching namespace", url: "/operators?events_sort%5BDateStart%5D=asc", feID: "events", want: true},
		{name: "different namespace", url: "/operators?users_search=test", feID: "events", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", tt.url, nil)
			if got := request.HasTableStateForTable(r, tt.feID); got != tt.want {
				t.Fatalf("HasTableStateForTable() = %v, want %v", got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Hidden columns + column order parsing
// ---------------------------------------------------------------------------

func TestNewTableRequest_HiddenColumns(t *testing.T) {
	t.Run("absent param leaves HiddenColumnsSet false", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/table", nil)
		tr := request.NewTableRequest(r)
		if tr.HiddenColumnsSet {
			t.Error("expected HiddenColumnsSet=false when param absent")
		}
		if len(tr.HiddenColumns) != 0 {
			t.Errorf("expected no hidden columns, got %v", tr.HiddenColumns)
		}
	})

	t.Run("present-empty means show everything", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/table?hidden_cols=", nil)
		tr := request.NewTableRequest(r)
		if !tr.HiddenColumnsSet {
			t.Error("expected HiddenColumnsSet=true when param present (even empty)")
		}
		if len(tr.HiddenColumns) != 0 {
			t.Errorf("expected empty hidden list, got %v", tr.HiddenColumns)
		}
	})

	t.Run("comma-separated keys parsed and trimmed", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/table?hidden_cols=name,%20email%20,age", nil)
		tr := request.NewTableRequest(r)
		if !tr.HiddenColumnsSet {
			t.Error("expected HiddenColumnsSet=true")
		}
		want := []string{"name", "email", "age"}
		if len(tr.HiddenColumns) != len(want) {
			t.Fatalf("expected %v, got %v", want, tr.HiddenColumns)
		}
		for i := range want {
			if tr.HiddenColumns[i] != want[i] {
				t.Fatalf("expected %v, got %v", want, tr.HiddenColumns)
			}
		}
	})
}

func TestNewTableRequest_ColumnOrder(t *testing.T) {
	t.Run("absent means no order", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/table", nil)
		tr := request.NewTableRequest(r)
		if len(tr.ColumnOrder) != 0 {
			t.Errorf("expected no column order, got %v", tr.ColumnOrder)
		}
	})

	t.Run("parses ordered keys", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/table?col_order=c,a,b", nil)
		tr := request.NewTableRequest(r)
		want := []string{"c", "a", "b"}
		if len(tr.ColumnOrder) != len(want) {
			t.Fatalf("expected %v, got %v", want, tr.ColumnOrder)
		}
		for i := range want {
			if tr.ColumnOrder[i] != want[i] {
				t.Fatalf("expected %v, got %v", want, tr.ColumnOrder)
			}
		}
	})
}
