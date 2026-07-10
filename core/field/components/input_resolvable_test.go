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

func TestSelectSearchDebounceUsesMilliseconds(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	selectField := NewSelectResolvable[inputResolvableModel, string]("Status").
		SearchDebounceMsFn(func(*ctxForm.Field[inputResolvableModel]) uint { return 275 })

	if got := selectField.DebounceMsInt.Get(ctx); got != 275 {
		t.Fatalf("expected SearchDebounceMsFn to resolve milliseconds, got %d", got)
	}
}
