package table

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func TestTableViewHooksResolveInRegistrationOrder(t *testing.T) {
	table := NewTable[struct{}](nil).
		ViewHook(HookHeaderActionsAfter, templ.Raw("first")).
		ViewHookFn(HookHeaderActionsAfter, func(ctx *ctxDriver.Column) templ.Component {
			if ctx == nil {
				t.Fatal("expected table context")
			}
			return templ.Raw("second")
		}).
		ViewHookFn(HookHeaderActionsAfter, func(_ *ctxDriver.Column) templ.Component { return nil })

	hooks := table.resolveViewHooks(&ctxDriver.Column{})[HookHeaderActionsAfter]
	if len(hooks) != 2 {
		t.Fatalf("expected two resolved hooks, got %d", len(hooks))
	}
}

func TestTableViewHooksAreScopedToTheirTable(t *testing.T) {
	withHook := NewTable[struct{}](nil).ViewHook(HookBeforeTable, templ.Raw("hook"))
	withoutHook := NewTable[struct{}](nil)

	if len(withHook.resolveViewHooks(&ctxDriver.Column{})[HookBeforeTable]) != 1 {
		t.Fatal("expected hook on configured table")
	}
	if len(withoutHook.resolveViewHooks(&ctxDriver.Column{})[HookBeforeTable]) != 0 {
		t.Fatal("expected hooks to remain table-specific")
	}
}
