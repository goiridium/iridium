package actions

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxaction"
)

func TestMenuActionGroupNameResolvesFromStaticAndCallbackValues(t *testing.T) {
	ctx := ctxaction.NewActionContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	action := NewMenuAction[*ctxaction.Action, struct{}]("edit").GroupName("Manage")

	if got := action.GroupNameStr.Get(ctx); got != "Manage" {
		t.Fatalf("expected static group name, got %q", got)
	}

	action.GroupNameFn(func(_ *ctxaction.Action) (string, error) { return "Danger", nil })
	if got := action.GroupNameStr.Get(ctx); got != "Danger" {
		t.Fatalf("expected callback group name, got %q", got)
	}
}
