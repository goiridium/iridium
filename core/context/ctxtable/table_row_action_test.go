package ctxtable

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxbase"
)

type routeParameterRow struct {
	ID uint
}

func TestTableRowRouteParametersUseCurrentModelID(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.SetPathValue("building", "4")
	model := &routeParameterRow{ID: 9}
	ctx := &TableRowAction[routeParameterRow]{
		Context: ctxbase.NewContext(request, nil),
		Model:   model,
	}

	if got := ctx.Param("building"); got != "4" {
		t.Fatalf("Param(building) = %q, want 4", got)
	}
	recordID, err := ctx.IntParam("id", 1, 12)
	if err != nil {
		t.Fatal(err)
	}
	if recordID != 9 {
		t.Fatalf("IntParam(id) = %d, want 9", recordID)
	}
}
