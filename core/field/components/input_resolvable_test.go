package components

import (
	"testing"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type inputResolvableModel struct{}

func TestInputResolvableDynamicValuesMatchStaticTypes(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	prefix := &icon.Icon{}
	postfix := &icon.Icon{}

	input := NewInputResolvable[inputResolvableModel, string]("Amount").
		PrefixIconFn(func(*ctxForm.Field[inputResolvableModel]) *icon.Icon { return prefix }).
		PostfixIconFn(func(*ctxForm.Field[inputResolvableModel]) *icon.Icon { return postfix }).
		NumericStepFn(func(*ctxForm.Field[inputResolvableModel]) float64 { return 0.25 })

	if got := input.PrefixIconObj.Get(ctx); got != prefix {
		t.Fatal("expected PrefixIconFn to resolve an icon")
	}
	if got := input.PostfixIconObj.Get(ctx); got != postfix {
		t.Fatal("expected PostfixIconFn to resolve an icon")
	}
	if got := input.NumericStepFlt.Get(ctx); got != 0.25 {
		t.Fatalf("expected NumericStepFn to preserve decimal steps, got %v", got)
	}
}

func TestInputResolvableLeavesInputModeToTheBrowserByDefault(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	input := NewInputResolvable[inputResolvableModel, string]("Name")

	if got := input.ModeStr.Get(ctx); got != "" {
		t.Fatalf("expected no default input mode, got %q", got)
	}

	input.ModeNone()
	if got := input.ModeStr.Get(ctx); got != "none" {
		t.Fatalf("expected ModeNone to suppress the virtual keyboard, got %q", got)
	}
}

func TestVisualPasswordFnControlsPresentationWithoutChangingInputType(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	input := NewInputResolvable[inputResolvableModel, string]("Secret").
		VisualPasswordFn(func(*ctxForm.Field[inputResolvableModel]) bool { return true })

	if !input.VisualPasswordBool.Get(ctx) {
		t.Fatal("expected VisualPasswordFn to enable visual masking")
	}
	if got := input.TypeStr.Get(ctx); got != "text" {
		t.Fatalf("expected visual password to keep text input type, got %q", got)
	}
}

func TestSelectSearchDebounceUsesMilliseconds(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	selectField := NewSelectResolvable[inputResolvableModel, string]("Status").
		SearchDebounceMsFn(func(*ctxForm.Field[inputResolvableModel]) uint { return 275 })

	if got := selectField.DebounceMsInt.Get(ctx); got != 275 {
		t.Fatalf("expected SearchDebounceMsFn to resolve milliseconds, got %d", got)
	}
}

func TestInputIntegerCallbacksReceiveEmptyStateAsTheirTypedZero(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}

	t.Run("integer", func(t *testing.T) {
		var received int
		input := NewInputResolvable[inputResolvableModel, string]("Amount").
			Integer().
			AfterStateUpdated(func(state int, _ *ctxForm.Field[inputResolvableModel]) (int, error) {
				received = state
				return state, nil
			})

		state, err := input.GetAfterStateUpdated()([]string{""}, ctx)
		if err != nil {
			t.Fatal(err)
		}
		if received != 0 || len(state) != 1 || state[0] != "0" {
			t.Fatalf("expected integer zero state, received %d and serialized %#v", received, state)
		}
	})

	t.Run("nullable integer", func(t *testing.T) {
		var called bool
		input := NewInputResolvable[inputResolvableModel, string]("Amount").
			NullableInteger().
			AfterStateUpdated(func(state *int, _ *ctxForm.Field[inputResolvableModel]) (*int, error) {
				called = true
				if state != nil {
					t.Fatalf("expected nil pointer, got %d", *state)
				}
				return state, nil
			})

		state, err := input.GetAfterStateUpdated()([]string{""}, ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !called || len(state) != 1 || state[0] != "" {
			t.Fatalf("expected nullable callback and empty serialization, got %#v", state)
		}
	})
}

func TestInputFloatCallbacksUseCanonicalTypes(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}

	t.Run("float", func(t *testing.T) {
		input := NewInputResolvable[inputResolvableModel, string]("Amount").
			Float().
			AfterStateUpdated(func(state float32, _ *ctxForm.Field[inputResolvableModel]) (float32, error) {
				if state != 2.5 {
					t.Fatalf("expected float64 state, got %v", state)
				}
				return state, nil
			})

		if _, err := input.GetAfterStateUpdated()([]string{"2.5"}, ctx); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("nullable float", func(t *testing.T) {
		input := NewInputResolvable[inputResolvableModel, string]("Amount").
			NullableFloat().
			AfterStateUpdated(func(state *float32, _ *ctxForm.Field[inputResolvableModel]) (*float32, error) {
				if state != nil {
					t.Fatalf("expected nil float pointer, got %v", *state)
				}
				return state, nil
			})

		if _, err := input.GetAfterStateUpdated()([]string{""}, ctx); err != nil {
			t.Fatal(err)
		}
	})
}
