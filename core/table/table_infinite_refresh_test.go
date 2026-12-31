package table

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/network/request"
)

func TestResolveInfiniteRefreshWindow(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		page     int
		perPage  int
		infinite bool
		want     infiniteRefreshWindow
	}{
		{name: "preserves loaded range", path: "/events/table/data?loaded_from_page=2&loaded_through_page=4", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 2, ThroughPage: 4, Offset: 10, Limit: 30}},
		{name: "keeps a bounded high-page range", path: "/events/table/data?loaded_from_page=91&loaded_through_page=100", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 91, ThroughPage: 100, Offset: 900, Limit: 100}},
		{name: "caps oversized ranges from the end", path: "/events/table/data?loaded_from_page=1&loaded_through_page=100", perPage: 25, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 81, ThroughPage: 100, Offset: 2000, Limit: request.MaxPerPage}},
		{name: "ignores regular tables", path: "/events/table/data?loaded_through_page=4", perPage: 10, infinite: false, want: infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}},
		{name: "supports rows-only refreshes", path: "/events/table/row?loaded_from_page=3&loaded_through_page=4", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 3, ThroughPage: 4, Offset: 20, Limit: 20}},
		{name: "joins the loaded row before it", path: "/events/table/row?loaded_from_page=3&loaded_through_page=4&row_before=20", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 3, ThroughPage: 4, Offset: 20, Limit: 20, RowBefore: "20"}},
		{name: "joins the loaded row after it", path: "/events/table/row?loaded_from_page=1&loaded_through_page=2&row_after=21", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 1, ThroughPage: 2, Offset: 0, Limit: 20, RowAfter: "21"}},
		{name: "has no row before the first page", path: "/events/table/row?loaded_from_page=1&loaded_through_page=2&row_before=20", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 1, ThroughPage: 2, Offset: 0, Limit: 20}},
		{name: "renders every loaded row again in a live refresh", path: "/events/table/row?live_refresh=true&loaded_from_page=3&loaded_through_page=4&row_before=20&row_after=41", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 3, ThroughPage: 4, Offset: 20, Limit: 20}},
		{name: "keeps ordinary row appends inactive", path: "/events/table/row?page=4", page: 4, perPage: 10, infinite: true, want: infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}},
		{name: "falls back to the initial window for invalid depth", path: "/events/table/data?loaded_through_page=invalid", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 1, ThroughPage: 3, Offset: 0, Limit: 30}},
		{name: "over-fetches the initial page render", path: "/events", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 1, ThroughPage: 3, Offset: 0, Limit: 30}},
		{name: "over-fetches full data reloads from the top", path: "/events/table/data", page: 1, perPage: 25, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 1, ThroughPage: 2, Offset: 0, Limit: 50}},
		{name: "keeps one page when it already fills the initial window", path: "/events", perPage: 50, infinite: true, want: infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}},
		{name: "caps the initial window to the client's retained pages", path: "/events", perPage: 1, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 1, ThroughPage: 10, Offset: 0, Limit: 10}},
		{name: "keeps deep-linked pages inactive", path: "/events?page=4", page: 4, perPage: 10, infinite: true, want: infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}},
		{name: "ignores the initial render of regular tables", path: "/events", perPage: 10, infinite: false, want: infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}},
		{name: "defaults invalid start to page one", path: "/events/table/data?loaded_from_page=invalid&loaded_through_page=4", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 1, ThroughPage: 4, Offset: 0, Limit: 40}},
		{name: "clamps start to final page", path: "/events/table/data?loaded_from_page=12&loaded_through_page=10", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 10, ThroughPage: 10, Offset: 90, Limit: 10}},
		{name: "keeps two pages of the largest size", path: "/events/table/row?loaded_from_page=3&loaded_through_page=4", perPage: request.MaxPerPage, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 3, ThroughPage: 4, Offset: 2 * request.MaxPerPage, Limit: 2 * request.MaxPerPage}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			if got := resolveInfiniteRefreshWindow(req, tt.page, tt.perPage, tt.infinite); got != tt.want {
				t.Fatalf("expected window %+v, got %+v", tt.want, got)
			}
		})
	}
}
