package table

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/network/request"
)

func TestResolveInfiniteRefreshWindow(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		perPage  int
		infinite bool
		want     infiniteRefreshWindow
	}{
		{name: "preserves loaded range", path: "/events/table/data?loaded_from_page=2&loaded_through_page=4", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 2, ThroughPage: 4, Offset: 10, Limit: 30}},
		{name: "keeps a bounded high-page range", path: "/events/table/data?loaded_from_page=91&loaded_through_page=100", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 91, ThroughPage: 100, Offset: 900, Limit: 100}},
		{name: "caps oversized ranges from the end", path: "/events/table/data?loaded_from_page=1&loaded_through_page=100", perPage: 25, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 81, ThroughPage: 100, Offset: 2000, Limit: request.MaxPerPage}},
		{name: "ignores regular tables", path: "/events/table/data?loaded_through_page=4", perPage: 10, infinite: false, want: infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}},
		{name: "supports rows-only refreshes", path: "/events/table/row?loaded_from_page=3&loaded_through_page=4", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 3, ThroughPage: 4, Offset: 20, Limit: 20}},
		{name: "keeps ordinary row appends inactive", path: "/events/table/row?page=4", perPage: 10, infinite: true, want: infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}},
		{name: "rejects invalid depth", path: "/events/table/data?loaded_through_page=invalid", perPage: 10, infinite: true, want: infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}},
		{name: "defaults invalid start to page one", path: "/events/table/data?loaded_from_page=invalid&loaded_through_page=4", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 1, ThroughPage: 4, Offset: 0, Limit: 40}},
		{name: "clamps start to final page", path: "/events/table/data?loaded_from_page=12&loaded_through_page=10", perPage: 10, infinite: true, want: infiniteRefreshWindow{Active: true, FromPage: 10, ThroughPage: 10, Offset: 90, Limit: 10}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			if got := resolveInfiniteRefreshWindow(req, tt.perPage, tt.infinite); got != tt.want {
				t.Fatalf("expected window %+v, got %+v", tt.want, got)
			}
		})
	}
}
