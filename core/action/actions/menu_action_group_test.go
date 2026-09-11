package actions

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxAction"
)

func TestMenuActionGroupNameResolvesFromStaticAndCallbackValues(t *testing.T) {
	ctx := ctxAction.NewActionContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	action := NewMenuActionResolvable[*ctxAction.Action, struct{}]("edit").GroupName("Manage")

	if got := action.GroupNameStr.Get(ctx); got != "Manage" {
		t.Fatalf("expected static group name, got %q", got)
	}

	action.GroupNameFn(func(_ *ctxAction.Action) string { return "Danger" })
	if got := action.GroupNameStr.Get(ctx); got != "Danger" {
		t.Fatalf("expected callback group name, got %q", got)
	}
}
