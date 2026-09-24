package table

import (
	"strings"
	"testing"

	coretable "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/config"
)

// The server can move an out-of-range page back to the last page, leaving the
// client's Alpine `page` stale. Previous/next must therefore navigate to
// absolute pages derived from the rendered page, not `page ± 1`.
func TestPaginatorPrevNextUseAbsoluteRenderedPage(t *testing.T) {
	info := coretable.NewPaginationInfo(3, 50, 10, nil, config.PaginationStyleFull)
	html := renderTableComponent(t, NewPaginator(info).Component())

	if strings.Contains(html, "setPage(page") {
		t.Fatalf("paginator must not navigate relative to client page state, got %s", html)
	}
	for _, want := range []string{`setPage(2)`, `setPage(4)`} {
		if !strings.Contains(html, want) {
			t.Fatalf("expected %s in paginator, got %s", want, html)
		}
	}
}
