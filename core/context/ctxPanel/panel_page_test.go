package ctxPanel

import (
	"net/http/httptest"
	"testing"
)

func TestRecordPageRouteParametersUseConfiguredRecordParameter(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.SetPathValue("campus", "2")
	request.SetPathValue("room", "7")
	ctx := NewPanelPageRecordContext[struct{}](request, nil, nil)
	ctx.RecordParamStr = "room"

	if got := ctx.Param("campus"); got != "2" {
		t.Fatalf("Param(campus) = %q, want 2", got)
	}
	room, err := ctx.IntParam("room", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if room != 7 {
		t.Fatalf("IntParam(room) = %d, want 7", room)
	}
}
