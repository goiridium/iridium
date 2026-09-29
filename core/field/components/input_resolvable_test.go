package components

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"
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

func TestInputPatternConfiguresBrowserAndServerValidation(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	pattern := `^[A-Za-z-]+$`
	input := NewInputResolvable[inputResolvableModel, string]("Name").
		Attributes(templ.Attributes{"aria-label": "Name"}).
		Pattern(pattern)

	if got := input.PatternStr.Get(ctx); got != pattern {
		t.Fatalf("expected pattern value %q, got %q", pattern, got)
	}
	attributes := input.AttributesMap.Get(ctx)
	if got := attributes["aria-label"]; got != "Name" {
		t.Fatalf("expected existing attribute to be preserved, got %v", got)
	}
	if _, ok := attributes["pattern"]; ok {
		t.Fatal("expected pattern to be carried by the input property, not custom attributes")
	}
	if len(input.ValidationRulesArr) != 1 {
		t.Fatalf("expected Pattern to add one server rule, got %d", len(input.ValidationRulesArr))
	}
	if err := input.ValidationRulesArr[0].Validate(ctx, []string{"alpha-beta"}); err != nil {
		t.Fatalf("expected matching value to pass server validation: %v", err)
	}
	if err := input.ValidationRulesArr[0].Validate(ctx, []string{"alpha_beta"}); err == nil {
		t.Fatal("expected non-matching value to fail server validation")
	}
}

func TestInputPatternFnResolvesBrowserAndServerValidation(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	input := NewInputResolvable[inputResolvableModel, string]("Name").PatternFn(
		func(*ctxForm.Field[inputResolvableModel]) string { return `^[a-z]+$` },
	)

	if got := input.PatternStr.Get(ctx); got != `^[a-z]+$` {
		t.Fatalf("expected dynamic pattern value, got %v", got)
	}
	if len(input.ValidationRulesArr) != 1 {
		t.Fatalf("expected PatternFn to add one server rule, got %d", len(input.ValidationRulesArr))
	}
	if err := input.ValidationRulesArr[0].Validate(ctx, []string{"lowercase"}); err != nil {
		t.Fatalf("expected dynamic matching value to pass: %v", err)
	}
	if err := input.ValidationRulesArr[0].Validate(ctx, []string{"MixedCase"}); err == nil {
		t.Fatal("expected dynamic non-matching value to fail")
	}
}

// A browser matches the pattern attribute against the whole value, but the
// server rule Pattern mirrored it into matched anywhere, so Pattern("[0-9]+")
// refused abc1def in the browser and accepted it from a crafted post. A
// second Pattern or PatternFn call changed the browser's pattern and left
// the first rule on the server.
func TestInputPatternMatchesTheWholeValueLikeTheBrowser(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	validate := func(input *InputResolvable[inputResolvableModel, string], value string) error {
		for _, rule := range input.ValidationRulesArr {
			if err := rule.Validate(ctx, []string{value}); err != nil {
				return err
			}
		}
		return nil
	}
	digits := func(*ctxForm.Field[inputResolvableModel]) string { return `[0-9]+` }

	for name, input := range map[string]*InputResolvable[inputResolvableModel, string]{
		"Pattern":   NewInputResolvable[inputResolvableModel, string]("Code").Pattern(`[0-9]+`),
		"PatternFn": NewInputResolvable[inputResolvableModel, string]("Code").PatternFn(digits),
	} {
		for _, value := range []string{"abc1def", "12a", "a12", "12\n"} {
			if err := validate(input, value); err == nil {
				t.Errorf("%s([0-9]+) accepted %q, which the browser refuses", name, value)
			}
		}
		if err := validate(input, "123"); err != nil {
			t.Errorf("%s([0-9]+) refused 123: %v", name, err)
		}
	}

	for name, input := range map[string]*InputResolvable[inputResolvableModel, string]{
		"Pattern twice":           NewInputResolvable[inputResolvableModel, string]("Code").Pattern(`[0-9]+`).Pattern(`[a-z]+`),
		"PatternFn, then Pattern": NewInputResolvable[inputResolvableModel, string]("Code").PatternFn(digits).Pattern(`[a-z]+`),
	} {
		if len(input.ValidationRulesArr) != 1 {
			t.Errorf("%s: %d server rules, want the latest pattern's only", name, len(input.ValidationRulesArr))
		}
		if err := validate(input, "abc"); err != nil {
			t.Errorf("%s: refused abc, which the browser's pattern [a-z]+ accepts: %v", name, err)
		}
		if err := validate(input, "123"); err == nil {
			t.Errorf("%s: accepted 123, which the browser's pattern [a-z]+ refuses", name)
		}
	}

	cleared := NewInputResolvable[inputResolvableModel, string]("Code").Pattern(`[0-9]+`).Pattern("")
	if len(cleared.ValidationRulesArr) != 0 || validate(cleared, "abc") != nil {
		t.Errorf("an empty Pattern left %d server rules", len(cleared.ValidationRulesArr))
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
		DebounceMsFn(func(*ctxForm.Field[inputResolvableModel]) uint { return 275 })

	if got := selectField.DebounceMsInt.Get(ctx); got != 275 {
		t.Fatalf("expected DebounceMsFn to resolve milliseconds, got %d", got)
	}
}

func TestSelectSearchValueReadsQueryAndFormValues(t *testing.T) {
	queryRequest, err := http.NewRequest(http.MethodPost, "/search?q=query-value", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := selectSearchValue(queryRequest)
	if err != nil {
		t.Fatalf("selectSearchValue returned an error: %v", err)
	}
	if got != "query-value" {
		t.Fatalf("expected query-string search, got %q", got)
	}

	formRequest, err := http.NewRequest(
		http.MethodPost,
		"/search",
		strings.NewReader(url.Values{"q": {"form-value"}}.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	formRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	got, err = selectSearchValue(formRequest)
	if err != nil {
		t.Fatalf("selectSearchValue returned an error: %v", err)
	}
	if got != "form-value" {
		t.Fatalf("expected form-body search, got %q", got)
	}
}

func TestSelectArrayCountBetweenConfiguresClientSelectionBounds(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	selectField := NewSelectResolvable[inputResolvableModel, string]("Tags").
		ArrayCountBetween(2, 4)

	if got := selectField.MinCountInt.Get(ctx); got != 2 {
		t.Fatalf("expected client minimum 2, got %d", got)
	}
	if got := selectField.MaxCountInt.Get(ctx); got != 4 {
		t.Fatalf("expected client maximum 4, got %d", got)
	}
	if len(selectField.ValidationRulesArr) != 1 {
		t.Fatalf("expected one server count rule, got %d", len(selectField.ValidationRulesArr))
	}
}

func TestSelectArrayCountBetweenFnConfiguresClientSelectionBounds(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	run := true
	selectField := NewSelectResolvable[inputResolvableModel, string]("Tags").
		ArrayCountBetweenFn(func(*ctxForm.Field[inputResolvableModel]) (int, int, bool) {
			return 1, 3, run
		})

	if got := selectField.MinCountInt.Get(ctx); got != 1 {
		t.Fatalf("expected client minimum 1, got %d", got)
	}
	if got := selectField.MaxCountInt.Get(ctx); got != 3 {
		t.Fatalf("expected client maximum 3, got %d", got)
	}

	run = false
	if min, max := selectField.MinCountInt.Get(ctx), selectField.MaxCountInt.Get(ctx); min != 0 || max != 0 {
		t.Fatalf("expected unbounded selection when the rule is skipped, got min %d max %d", min, max)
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
