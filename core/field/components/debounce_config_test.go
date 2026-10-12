package components

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
)

// A field copied the app's InputDebounceMs when it was built, usually before
// NewIridiumApp(cfg) sets it (in a package-level variable, say), so a live
// field kept the default 500ms. The configured value is read when the field
// resolves; a field's own DebounceMs still wins. A select's remote search
// debounce is read the same way.
func TestFieldsReadTheConfiguredDebounceWhenTheyResolve(t *testing.T) {
	plain := NewInputResolvable[inputResolvableModel, string]("Name").Live()
	own := NewInputResolvable[inputResolvableModel, string]("Code").Live().DebounceMs(250)
	kind := NewSelectResolvable[inputResolvableModel, string]("Kind")
	previous := config.Config.InputDebounceMs
	config.Config.InputDebounceMs = 100
	t.Cleanup(func() { config.Config.InputDebounceMs = previous })

	ctx := &ctxForm.Field[inputResolvableModel]{
		FormSubmit: *ctxForm.NewFormSubmitContext[inputResolvableModel](
			httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), &inputResolvableModel{}, enum.FormOperationCreate, nil,
		),
	}
	for name, tc := range map[string]struct {
		field *InputResolvable[inputResolvableModel, string]
		want  uint
	}{"built before the config": {plain, 100}, "with its own DebounceMs": {own, 250}} {
		concrete, err := bootstrap.ResolveConcreteWithContext[*InputResolvable[inputResolvableModel, string], *InputConcrete](ctx, resolvers.InputResolver, tc.field)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if concrete.DebounceMsInt != tc.want {
			t.Errorf("%s: debounce %dms, want %dms", name, concrete.DebounceMsInt, tc.want)
		}
	}
	concrete, err := bootstrap.ResolveConcreteWithContext[*SelectResolvable[inputResolvableModel, string], *SelectConcrete](ctx, resolvers.SelectResolver, kind)
	if err != nil {
		t.Fatal(err)
	}
	if got := concrete.SelectBlock.RemoteSearchDebounceMs; got != 100 {
		t.Errorf("a select built before the config searches after %dms, want 100ms", got)
	}
}
