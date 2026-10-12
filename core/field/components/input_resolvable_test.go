package components

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/types"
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
	if input.patternRule == nil {
		t.Fatal("expected Pattern to set a server rule")
	}
	if err := validateServerRules(input, "alpha-beta"); err != nil {
		t.Fatalf("expected matching value to pass server validation: %v", err)
	}
	if err := validateServerRules(input, "alpha_beta"); err == nil {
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
	if input.patternRule == nil {
		t.Fatal("expected PatternFn to set a server rule")
	}
	if err := validateServerRules(input, "lowercase"); err != nil {
		t.Fatalf("expected dynamic matching value to pass: %v", err)
	}
	if err := validateServerRules(input, "MixedCase"); err == nil {
		t.Fatal("expected dynamic non-matching value to fail")
	}
}

// A browser matches the pattern attribute against the whole value, but the
// server rule Pattern mirrored it into matched anywhere, so Pattern("[0-9]+")
// refused abc1def in the browser and accepted it from a crafted post. A
// second Pattern or PatternFn call changed the browser's pattern and left
// the first rule on the server.
func TestInputPatternMatchesTheWholeValueLikeTheBrowser(t *testing.T) {
	validate := validateServerRules[string]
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
		if err := validate(input, "abc"); err != nil {
			t.Errorf("%s: refused abc, which the browser's pattern [a-z]+ accepts: %v", name, err)
		}
		if err := validate(input, "123"); err == nil {
			t.Errorf("%s: accepted 123, which the browser's pattern [a-z]+ refuses", name)
		}
	}

	cleared := NewInputResolvable[inputResolvableModel, string]("Code").Pattern(`[0-9]+`).Pattern("")
	if cleared.patternRule != nil || validate(cleared, "abc") != nil {
		t.Error("an empty Pattern left its server rule")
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

// validateServerRules runs the rules a resolved input checks on the server:
// its explicit rules and the implicit ones its type, limits and pattern add.
func validateServerRules[Val types.Value](input *InputResolvable[inputResolvableModel, Val], value string) error {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	concrete := NewInputConcrete("Value")
	concrete.ImplicitRulesBool = input.ImplicitRulesBool
	concrete.TypeStr = input.TypeStr.Get(ctx)
	concrete.NumericStepFlt = input.NumericStepFlt.Get(ctx)
	concrete.MinValueFlt, concrete.MaxValueFlt = input.MinValueFlt.Get(ctx), input.MaxValueFlt.Get(ctx)
	concrete.MinValueSetBool, concrete.MaxValueSetBool = input.MinValueSetBool, input.MaxValueSetBool
	concrete.MinLengthInt, concrete.MaxLengthInt = input.MinLengthInt.Get(ctx), input.MaxLengthInt.Get(ctx)
	concrete.IntegerBool = input.integerBool
	if input.patternRule != nil {
		concrete.PatternRule = input.patternRule
	}
	serverRules := concrete.GenerateImplicitRules()
	for _, rule := range input.ValidationRulesArr {
		serverRules = append(serverRules, rule)
	}
	for _, rule := range serverRules {
		if err := rule.Validate(ctx, []string{value}); err != nil {
			return err
		}
	}
	return nil
}

// Email, Number, Integer, Float (and their nullable forms) and Pattern added
// their rules to the field's own rules as they were called, so
// NoImplicitRules removed them only when it came first:
// .Email().NoImplicitRules() still refused "notanemail". They are implicit
// rules now, so the order doesn't matter.
func TestNoImplicitRulesWorksWhereverItIsCalled(t *testing.T) {
	type M = inputResolvableModel
	email := func() *InputResolvable[M, string] { return NewInputResolvable[M, string]("Email").Email() }
	pattern := func() *InputResolvable[M, string] { return NewInputResolvable[M, string]("Code").Pattern("^[0-9]+$") }
	integer := func() *InputResolvable[M, int] { return NewInputResolvable[M, string]("Count").Integer() }

	refused := map[string]error{
		"Email":   validateServerRules(email(), "notanemail"),
		"Pattern": validateServerRules(pattern(), "abc"),
		"Integer": validateServerRules(integer(), "1.5"),
	}
	for name, err := range refused {
		if err == nil {
			t.Errorf("%s with its implicit rules accepted an invalid value", name)
		}
	}

	accepted := map[string]error{
		"Email, then NoImplicitRules":   validateServerRules(email().NoImplicitRules(), "notanemail"),
		"NoImplicitRules, then Email":   validateServerRules(NewInputResolvable[M, string]("Email").NoImplicitRules().Email(), "notanemail"),
		"Pattern, then NoImplicitRules": validateServerRules(pattern().NoImplicitRules(), "abc"),
		"Integer, then NoImplicitRules": validateServerRules(integer().NoImplicitRules(), "1.5"),
	}
	for name, err := range accepted {
		if err != nil {
			t.Errorf("%s still refused the value: %v", name, err)
		}
	}
}
