package table

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/network/request"
)

func TestInfiniteRefreshThroughPage(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		perPage  int
		infinite bool
		want     int
	}{
		{name: "preserves loaded depth", path: "/events/table/data?loaded_through_page=4", perPage: 10, infinite: true, want: 4},
		{name: "caps total refreshed rows", path: "/events/table/data?loaded_through_page=100", perPage: 25, infinite: true, want: request.MaxPerPage / 25},
		{name: "ignores regular tables", path: "/events/table/data?loaded_through_page=4", perPage: 10, infinite: false, want: 1},
		{name: "supports rows-only refreshes", path: "/events/table/row?loaded_through_page=4", perPage: 10, infinite: true, want: 4},
		{name: "keeps ordinary row appends at one page", path: "/events/table/row?page=4", perPage: 10, infinite: true, want: 1},
		{name: "rejects invalid depth", path: "/events/table/data?loaded_through_page=invalid", perPage: 10, infinite: true, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			if got := infiniteRefreshThroughPage(req, tt.perPage, tt.infinite); got != tt.want {
				t.Fatalf("expected page depth %d, got %d", tt.want, got)
			}
		})
	}
}
