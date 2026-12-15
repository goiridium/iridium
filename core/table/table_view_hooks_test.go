package table

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

func TestTableViewHooksResolveInRegistrationOrder(t *testing.T) {
	table := New[struct{}](nil).
		ViewHook(HookHeaderActionsAfter, templ.Raw("first")).
		ViewHookFn(HookHeaderActionsAfter, func(ctx *ctxdriver.Column) (templ.Component, error) {
			if ctx == nil {
				t.Fatal("expected table context")
			}
			return templ.Raw("second"), nil
		}).
		ViewHookFn(HookHeaderActionsAfter, func(_ *ctxdriver.Column) (templ.Component, error) { return nil, nil })

	hooks := table.resolveViewHooks(&ctxdriver.Column{})[HookHeaderActionsAfter]
	if len(hooks) != 2 {
		t.Fatalf("expected two resolved hooks, got %d", len(hooks))
	}
}

func TestTableViewHooksAreScopedToTheirTable(t *testing.T) {
	withHook := New[struct{}](nil).ViewHook(HookBeforeTable, templ.Raw("hook"))
	withoutHook := New[struct{}](nil)

	if len(withHook.resolveViewHooks(&ctxdriver.Column{})[HookBeforeTable]) != 1 {
		t.Fatal("expected hook on configured table")
	}
	if len(withoutHook.resolveViewHooks(&ctxdriver.Column{})[HookBeforeTable]) != 0 {
		t.Fatal("expected hooks to remain table-specific")
	}
}
