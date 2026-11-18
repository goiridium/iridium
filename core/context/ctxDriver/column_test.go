package ctxDriver

import (
	"testing"

	"github.com/goiridium/iridium/network/request"
)

func TestPaginationBounds(t *testing.T) {
	ctx := &Column{Table: Table{TableRequest: request.TableRequest{Page: 8, PerPage: 25}}}
	offset, limit := ctx.PaginationBounds()
	if offset != 175 || limit != 25 {
		t.Fatalf("expected regular bounds 175,25; got %d,%d", offset, limit)
	}

	ctx.PaginationWindow = &PaginationWindow{Offset: 1750, Limit: 250}
	offset, limit = ctx.PaginationBounds()
	if offset != 1750 || limit != 250 {
		t.Fatalf("expected window bounds 1750,250; got %d,%d", offset, limit)
	}
}

func TestPaginationBoundsDoesNotOverflow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	ctx := &Column{Table: Table{TableRequest: request.TableRequest{Page: maxInt, PerPage: 500}}}
	offset, limit := ctx.PaginationBounds()
	if offset != maxInt || limit != 500 {
		t.Fatalf("expected saturated bounds %d,500; got %d,%d", maxInt, offset, limit)
	}
}
