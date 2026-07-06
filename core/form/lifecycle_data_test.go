package form

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func TestLifecycleSetDataNormalisesNilValues(t *testing.T) {
	ctx := ctxForm.NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)
	manager := &FormLifecycleManager[struct{}]{FormCtx: ctx}

	manager.setData(nil)
	manager.Data.Set("Name", "Iridium")

	if got := ctx.Data.Get("Name"); got != "Iridium" {
		t.Fatalf("expected lifecycle and context to share writable data, got %q", got)
	}
}
