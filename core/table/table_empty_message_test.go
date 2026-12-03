package table

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/request"
)

// An empty table said "No results found", the select field's message for a
// search with no options (fields.select.no_options). It has its own message,
// ui.table.empty, in every locale.
func TestAnEmptyTableHasItsOwnMessage(t *testing.T) {
	ctx := ctxdriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	definition := New[tableDriverContextModel](tableDriverContextTestDriver{})
	if got, want := definition.EmptyMessageStr.Get(&ctx.Table), i18n.T(ctx, "ui.table.empty"); got != want || got == i18n.T(ctx, "fields.select.no_options") {
		t.Errorf("empty table message %q, want ui.table.empty (%q)", got, want)
	}
}
