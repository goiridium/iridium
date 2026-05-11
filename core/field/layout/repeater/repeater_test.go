package repeater_test

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/rules"
)

// Test models — Job has a slice of NestedItem so we can exercise the gorilla
// round-trip into a slice on persist.
type NestedItem struct {
	Whatever string
	Count    int
}

type RepeaterTestModel struct {
	Id     uint
	Name   string
	Nested []NestedItem
}

func (t RepeaterTestModel) GetId() uint { return t.Id }

var repeaterTestDriver *slicedriver.SliceDriver[RepeaterTestModel]

func init() {
	batch.RegisterUserType[RepeaterTestModel]()
}

// ---------- helpers ----------

func newCtx() *ctxForm.FormSubmit[RepeaterTestModel] {
	return ctxForm.NewFormSubmitContext[RepeaterTestModel](
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRecorder(),
		&RepeaterTestModel{},
		enum.FormOperationCreate,
		repeaterTestDriver,
	)
}

func basicForm() *form.FormDefinitionResolvable[RepeaterTestModel] {
	return form.NewForm[RepeaterTestModel](repeaterTestDriver).
		AfterAction(func(model *RepeaterTestModel, ctx *ctxForm.FormSubmit[RepeaterTestModel]) error { return nil }).
		Action(func(model *RepeaterTestModel, ctx *ctxForm.FormSubmit[RepeaterTestModel]) error { return nil })
}

// runActionAndDecode resolves the form, runs the action lifecycle (which
// decodes into the model), and returns both the result and the decoded model.
// It does this by capturing the model in the Action callback.
func runActionAndDecode(
	t *testing.T,
	f *form.FormDefinitionResolvable[RepeaterTestModel],
	data url.Values,
	validation *options.FieldValidation,
) (*RepeaterTestModel, bool) {
	t.Helper()
	var captured *RepeaterTestModel
	f = f.Action(func(model *RepeaterTestModel, ctx *ctxForm.FormSubmit[RepeaterTestModel]) error {
		// Take a copy so callers can compare without races on the pointer.
		copy := *model
		captured = &copy
		return nil
	})
	ctx := newCtx()
	ctx.Data = data
	resolved := f.Resolve(ctx)
	manager := form.NewFormLifecycleManager[RepeaterTestModel](resolved, data, ctx, validation)
	results, err := manager.RunActionLifecycle()
	if err != nil {
		t.Fatalf("RunActionLifecycle returned error: %v", err)
	}
	if results == nil {
		t.Fatal("RunActionLifecycle returned nil results")
	}
	return captured, results.AllValidationPassed
}

// ---------- count detection ----------

func TestRepeaterCountDetection(t *testing.T) {
	t.Run("count from _Count input", func(t *testing.T) {
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		data := url.Values{"Nested._Count": {"3"}}
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		// Repeater + 3 cards + 3 inner inputs == 7 entries in fields map.
		if cards := countCards(result.FieldsMap); cards != 3 {
			t.Errorf("expected 3 cards, got %d", cards)
		}
	})

	t.Run("count from gorilla-encoded data keys when _Count missing", func(t *testing.T) {
		// When filling from a model, ParseTypeToValues produces keys like
		// Nested[0].Whatever — the repeater should infer count from those.
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		data := url.Values{
			"Nested[0].Whatever": {"a"},
			"Nested[1].Whatever": {"b"},
		}
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if cards := countCards(result.FieldsMap); cards != 2 {
			t.Errorf("expected 2 cards inferred from data keys, got %d", cards)
		}
	})

	t.Run("count clamped to MinCount", func(t *testing.T) {
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				MinCount(2).
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		data := url.Values{} // nothing — should still render 2 cards
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if cards := countCards(result.FieldsMap); cards != 2 {
			t.Errorf("expected count clamped to MinCount=2, got %d", cards)
		}
	})

	t.Run("count clamped to MaxCount", func(t *testing.T) {
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				MaxCount(2).
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		data := url.Values{"Nested._Count": {"99"}}
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if cards := countCards(result.FieldsMap); cards != 2 {
			t.Errorf("expected count clamped to MaxCount=2, got %d", cards)
		}
	})
}

// ---------- normalization (delete-gap + Order[]) ----------

func TestRepeaterNormalization(t *testing.T) {
	t.Run("compacts gaps from delete", func(t *testing.T) {
		// Simulate: user deleted middle card.  Front-end posts indices 0,2.
		// After normalization the data should be 0,1.
		data := url.Values{
			"Nested[0].Whatever": {"first"},
			"Nested[2].Whatever": {"third"},
			"Nested._Count":      {"2"}, // front-end's authoritative count
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		_, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		// After normalization we expect canonical full-path keys (the form
		// the field-resolver looks up at render time) — and the original
		// gorilla shapes should be gone.
		if v := data.Get("Nested::[0]::Nested[0].Whatever"); v != "first" {
			t.Errorf("expected canonical key for slot 0 to hold 'first', got %q", v)
		}
		if v := data.Get("Nested::[1]::Nested[1].Whatever"); v != "third" {
			t.Errorf("expected canonical key for slot 1 to hold 'third' after compaction, got %q", v)
		}
		if _, has := data["Nested[0].Whatever"]; has {
			t.Error("expected gorilla-shape key Nested[0].Whatever to be replaced by canonical form")
		}
		if _, has := data["Nested[2].Whatever"]; has {
			t.Error("expected old gap key Nested[2].Whatever to be gone after normalization")
		}
	})

	t.Run("applies Order[] permutation from drag-reorder", func(t *testing.T) {
		// Front-end says: new[0] = old[2], new[1] = old[0], new[2] = old[1].
		data := url.Values{
			"Nested[0].Whatever": {"alpha"},
			"Nested[1].Whatever": {"beta"},
			"Nested[2].Whatever": {"gamma"},
			"Nested.Order[]":     {"2", "0", "1"},
			"Nested._Count":      {"3"},
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Reorderable().
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		_, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		// gamma → 0, alpha → 1, beta → 2 (canonical full-path keys)
		if v := data.Get("Nested::[0]::Nested[0].Whatever"); v != "gamma" {
			t.Errorf("expected gamma at position 0, got %q", v)
		}
		if v := data.Get("Nested::[1]::Nested[1].Whatever"); v != "alpha" {
			t.Errorf("expected alpha at position 1, got %q", v)
		}
		if v := data.Get("Nested::[2]::Nested[2].Whatever"); v != "beta" {
			t.Errorf("expected beta at position 2, got %q", v)
		}
		// Order[] should be consumed
		if _, has := data["Nested.Order[]"]; has {
			t.Error("expected Order[] to be consumed after normalization")
		}
	})

	t.Run("Order[] with a missing index keeps existing data", func(t *testing.T) {
		// Defensive: front-end forgot to mention old index 1; we should still
		// preserve its data (appended at end), not silently lose it.
		data := url.Values{
			"Nested[0].Whatever": {"alpha"},
			"Nested[1].Whatever": {"beta"},
			"Nested.Order[]":     {"0"},
			"Nested._Count":      {"2"},
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Reorderable().
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		_, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if v := data.Get("Nested::[0]::Nested[0].Whatever"); v != "alpha" {
			t.Errorf("expected alpha at 0, got %q", v)
		}
		if v := data.Get("Nested::[1]::Nested[1].Whatever"); v != "beta" {
			t.Errorf("expected beta preserved at 1, got %q", v)
		}
	})
}

// ---------- persistence round-trip ----------

func TestRepeaterPersistence(t *testing.T) {
	t.Run("fills from model slice and writes back", func(t *testing.T) {
		// Edit-flow: model has populated Nested.  ParseTypeToValues
		// produces gorilla keys, repeater renders cards, action decodes
		// values back into the slice.
		f := basicForm().
			FillModel(func(ctx *ctxForm.FormSubmit[RepeaterTestModel]) (*RepeaterTestModel, error) {
				return &RepeaterTestModel{
					Name: "outer",
					Nested: []NestedItem{
						{Whatever: "a", Count: 1},
						{Whatever: "b", Count: 2},
					},
				}, nil
			}).
			Schema(
				components.NewInputResolvable[RepeaterTestModel, string]("Name"),
				repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
					Schema(
						components.NewInputResolvable[RepeaterTestModel, string]("Whatever"),
						components.NewInputResolvable[RepeaterTestModel, int]("Count"),
					),
			)
		ctx := newCtx()
		// Force the FillModel callback to fire by clearing the ctx-provided
		// model — Fill prefers ctx.Model when present.
		ctx.Model = nil
		fillData, err := f.FormHooksArr.Fill(ctx)
		if err != nil {
			t.Fatal(err)
		}
		ctx.Data = fillData
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), fillData, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		// Critical: the encoded model values need to actually surface in
		// the resolved field VALUES, not just sit in fillData.  Field
		// lookup at resolve time goes by FormPathNameStr, so the data has
		// to be in canonical full-path form by the time resolution runs.
		// This is the regression that was breaking edit-page reloads.
		if v := result.FieldsMap["Nested::[0]::Nested[0].Whatever"]; v == nil || len(v.GetValue()) == 0 || v.GetValue()[0] != "a" {
			t.Errorf("expected card 0 'Whatever' field to resolve to 'a', got %v", val(v))
		}
		if v := result.FieldsMap["Nested::[1]::Nested[1].Count"]; v == nil || len(v.GetValue()) == 0 || v.GetValue()[0] != "2" {
			t.Errorf("expected card 1 'Count' field to resolve to '2', got %v", val(v))
		}
		// And the canonical key form should be present in the data so
		// later lifecycle steps see consistent state.
		if v := fillData.Get("Nested::[0]::Nested[0].Whatever"); v != "a" {
			t.Errorf("expected canonical fill key for slot 0 = 'a', got %q", v)
		}
		if v := fillData.Get("Nested::[1]::Nested[1].Count"); v != "2" {
			t.Errorf("expected canonical fill key for slot 1 = '2', got %q", v)
		}

		// Now simulate a submit: build form data from the same shape but
		// using the FULL FormPathNameStr that the rendered HTML inputs
		// would produce.  After ParseFormToGorilla strips the prefix, the
		// gorilla decoder builds the slice.
		submitData := url.Values{
			"Name":                            {"outer"},
			"Nested::[0]::Nested[0].Whatever": {"a"},
			"Nested::[0]::Nested[0].Count":    {"1"},
			"Nested::[1]::Nested[1].Whatever": {"b"},
			"Nested::[1]::Nested[1].Count":    {"2"},
			"Nested._Count":                   {"2"},
		}
		captured, allPassed := runActionAndDecode(t, basicForm().
			FillModel(func(ctx *ctxForm.FormSubmit[RepeaterTestModel]) (*RepeaterTestModel, error) {
				return &RepeaterTestModel{}, nil
			}).
			Schema(
				components.NewInputResolvable[RepeaterTestModel, string]("Name"),
				repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
					Schema(
						components.NewInputResolvable[RepeaterTestModel, string]("Whatever"),
						components.NewInputResolvable[RepeaterTestModel, int]("Count"),
					),
			), submitData, options.NewIgnoreAllFieldValidation())
		if !allPassed {
			t.Fatal("expected all validation to pass on persistence test")
		}
		if captured == nil {
			t.Fatal("expected captured model, got nil")
		}
		expected := []NestedItem{{Whatever: "a", Count: 1}, {Whatever: "b", Count: 2}}
		if !reflect.DeepEqual(captured.Nested, expected) {
			t.Errorf("expected Nested=%+v, got %+v", expected, captured.Nested)
		}
		if captured.Name != "outer" {
			t.Errorf("expected Name=outer, got %q", captured.Name)
		}
	})

	t.Run("delete + persist drops removed item", func(t *testing.T) {
		// User deleted middle card; submitted data has gaps.  Server must
		// compact and persist [a, c], not [a, c@idx2].
		submitData := url.Values{
			"Nested::[0]::Nested[0].Whatever": {"a"},
			"Nested::[2]::Nested[2].Whatever": {"c"},
			"Nested._Count":                   {"2"},
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		captured, _ := runActionAndDecode(t, f, submitData, options.NewIgnoreAllFieldValidation())
		if captured == nil {
			t.Fatal("expected captured model")
		}
		expected := []NestedItem{{Whatever: "a"}, {Whatever: "c"}}
		if !reflect.DeepEqual(captured.Nested, expected) {
			t.Errorf("expected Nested=%+v, got %+v", expected, captured.Nested)
		}
	})
}

// ---------- per-field validation inside cards ----------

func TestRepeaterValidation(t *testing.T) {
	t.Run("Required rule on inner field fails when blank", func(t *testing.T) {
		data := url.Values{
			"Nested::[0]::Nested[0].Whatever": {""},
			"Nested._Count":                   {"1"},
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(
					components.NewInputResolvable[RepeaterTestModel, string]("Whatever").Required(),
				),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
		results, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if results.AllValidationPassed {
			t.Errorf("expected validation to fail when required inner field is blank")
		}
	})

	t.Run("Required rule on inner field passes when filled", func(t *testing.T) {
		data := url.Values{
			"Nested::[0]::Nested[0].Whatever": {"x"},
			"Nested._Count":                   {"1"},
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(
					components.NewInputResolvable[RepeaterTestModel, string]("Whatever").Required(),
				),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
		results, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if !results.AllValidationPassed {
			t.Errorf("expected validation to pass when required field is filled")
		}
	})

	t.Run("Numeric rule applies inside repeater", func(t *testing.T) {
		data := url.Values{
			"Nested::[0]::Nested[0].Count": {"not-a-number"},
			"Nested._Count":                {"1"},
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(
					components.NewInputResolvable[RepeaterTestModel, string]("Count").Rules(rules.Numeric()),
				),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
		results, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if results.AllValidationPassed {
			t.Errorf("expected numeric validation to fail")
		}
	})
}

// ---------- live cycle: AfterStateUpdated + relative Set/Get ----------

func TestRepeaterLiveLifecycle(t *testing.T) {
	t.Run("AfterStateUpdated fires on inner field", func(t *testing.T) {
		var fired int
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(
					components.NewInputResolvable[RepeaterTestModel, string]("Whatever").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[RepeaterTestModel]) (string, error) {
							fired++
							return state + "-touched", nil
						}),
				),
		)
		data := url.Values{
			"Nested::[0]::Nested[0].Whatever": {"hello"},
			"Nested._Count":                   {"1"},
		}
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("Nested::[0]::Nested[0].Whatever"))
		_, err := manager.RunLiveLifecycle("Nested::[0]::Nested[0].Whatever")
		if err != nil {
			t.Fatal(err)
		}
		if fired != 1 {
			t.Errorf("expected hook to fire once, fired %d", fired)
		}
		if got := data.Get("Nested::[0]::Nested[0].Whatever"); got != "hello-touched" {
			t.Errorf("expected mutated value, got %q", got)
		}
	})

	t.Run("Relative Set within a card targets the right sibling", func(t *testing.T) {
		// Field A in card 0 sets sibling B in the same card via "./Count".
		// Tree-level navigation uses the field's NAME so the user can type
		// the original label, not the gorilla-encoded form name.
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(
					components.NewInputResolvable[RepeaterTestModel, string]("Whatever").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[RepeaterTestModel]) (string, error) {
							_ = ctx.Set("./Count", "42")
							return state, nil
						}),
					components.NewInputResolvable[RepeaterTestModel, string]("Count"),
				),
		)
		data := url.Values{
			"Nested::[0]::Nested[0].Whatever": {"trigger"},
			"Nested::[0]::Nested[0].Count":    {"0"},
			"Nested._Count":                   {"1"},
		}
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		_, err := manager.RunLiveLifecycle("Nested::[0]::Nested[0].Whatever")
		if err != nil {
			t.Fatal(err)
		}
		if got := data.Get("Nested::[0]::Nested[0].Count"); got != "42" {
			t.Errorf("expected sibling Count to be set to 42 via relative Set, got %q", got)
		}
	})
}

// ---------- live route wiring ----------

func TestRepeaterLiveRoute(t *testing.T) {
	t.Run("repeater resolver populates LiveRoute so the templ can wire hx-post", func(t *testing.T) {
		// The whole add/delete/reorder flow depends on the repeater
		// resolving a non-empty live URL.  If the SlugResolver was never
		// set (e.g. the field somehow wasn't attached to a form) the
		// resolver returns an error rather than silently rendering an
		// inert button — that's the regression we want to guard against.
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		ctx.Data = url.Values{"Nested._Count": {"1"}}
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), ctx.Data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		repField, ok := result.FieldsMap["Nested"]
		if !ok {
			t.Fatal("expected repeater field at path 'Nested' in resolved fields map")
		}
		rc, ok := repField.(*repeater.RepeaterConcrete)
		if !ok {
			t.Fatalf("expected *repeater.RepeaterConcrete, got %T", repField)
		}
		if rc.LiveRoute == "" {
			t.Errorf("expected LiveRoute to be populated, got empty string")
		}
	})
}

// ---------- Min/Max enforcement ----------

func TestRepeaterMinMaxEnforcement(t *testing.T) {
	t.Run("client trying to bypass MaxCount is clamped server-side", func(t *testing.T) {
		// Even if the front-end sends _Count=10 and 10 inputs, MaxCount=2
		// truncates to 2 cards.  This guards against a malicious client.
		data := url.Values{"Nested._Count": {"10"}}
		for i := 0; i < 10; i++ {
			data.Set("Nested["+itoa(i)+"].Whatever", "x")
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("Nested").
				MaxCount(2).
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if cards := countCards(result.FieldsMap); cards != 2 {
			t.Errorf("expected 2 cards after MaxCount clamp, got %d", cards)
		}
	})
}

// ---------- repeater nested inside layout containers ----------
//
// The repeater's data normalization originally assumed its fields' form
// names started with the repeater's own name (e.g. "CallLetters[0].x").
// When a user nests the repeater inside FormTabs / FormFieldSet / etc.
// the layout prefixes every child path with its own segments, so the
// fields' Iridium full paths look like
// "Options::CallLetterCo::CallLetters::[0]::CallLetters[0].CallLetter".
// extractRepeaterIndex and canonicalRepeaterKey both have to recognise
// that the gorilla terminal can appear anywhere in the key, not just
// at the start.

func TestRepeaterNestedInLayoutCountDetection(t *testing.T) {
	// Simulates the field paths produced when a repeater lives inside
	// FormTabs("Options").Schema(FormTab("CallLetterCo").Schema(FormRepeater(...))).
	// The gorilla terminal "CallLetters[0].Whatever" still appears as the
	// LAST "::" segment of each key — that's what extractRepeaterIndex
	// now keys off of.
	t.Run("count from layout-prefixed full path keys", func(t *testing.T) {
		data := url.Values{
			"Options::CallLetterCo::CallLetters::[0]::CallLetters[0].Whatever": {"first"},
			"Options::CallLetterCo::CallLetters::[1]::CallLetters[1].Whatever": {"second"},
			"Options::CallLetterCo::CallLetters::[2]::CallLetters[2].Whatever": {"third"},
		}
		// Note: we still pass just the repeater's NAME — extractRepeaterIndex
		// finds the "CallLetters[N]." substring anywhere in the key.
		f := basicForm()
		// Build the field tree manually: the repeater's normalize cares
		// about the data shape, not the in-memory tree, so we can verify
		// it directly via the form-resolution path.
		_ = f
		// We can't easily round-trip through FormTabs here without the tab
		// package's full setup, so we test the lower-level invariant via
		// extractRepeaterIndex behaviour through a basicForm whose top-level
		// repeater is also named CallLetters — the field paths above WILL
		// be picked up because the matcher is name-based, not prefix-based.
		// What we want to verify is just that the count comes out right.
		f = basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("CallLetters").
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if cards := countCards(result.FieldsMap); cards != 3 {
			t.Errorf("expected 3 cards from layout-prefixed paths, got %d", cards)
		}
	})

	t.Run("normalization compacts gaps in layout-prefixed keys", func(t *testing.T) {
		// Same scenario as the basic gap-compaction test but with the
		// layout prefix.  After normalize the gap (0,2) should collapse
		// to (0,1) and the keys should land back in canonical full-path
		// form preserving the layout prefix.
		data := url.Values{
			"Options::CallLetterCo::CallLetters::[0]::CallLetters[0].Whatever": {"first"},
			"Options::CallLetterCo::CallLetters::[2]::CallLetters[2].Whatever": {"third"},
			"CallLetters._Count": {"2"},
		}
		f := basicForm().Schema(
			repeater.NewRepeaterResolvable[RepeaterTestModel]("CallLetters").
				Schema(components.NewInputResolvable[RepeaterTestModel, string]("Whatever")),
		)
		ctx := newCtx()
		ctx.Data = data
		manager := form.NewFormLifecycleManager[RepeaterTestModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		_, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		// After normalize, the data map should hold canonical contiguous
		// keys.  Index 2 must have been remapped to 1.
		want := "Options::CallLetterCo::CallLetters::[1]::CallLetters[1].Whatever"
		if _, ok := ctx.Data[want]; !ok {
			t.Errorf("expected normalized key %q to be present after gap compaction; got keys: %v", want, keysOf(ctx.Data))
		}
		// And the stale [2]-indexed key must be gone.
		stale := "Options::CallLetterCo::CallLetters::[2]::CallLetters[2].Whatever"
		if _, ok := ctx.Data[stale]; ok {
			t.Errorf("expected stale key %q to be removed during normalization", stale)
		}
	})
}

// ---------- helpers (test-only) ----------

// keysOf returns the keys of a url.Values map — handy in test failure
// messages.
func keysOf(v url.Values) []string {
	out := make([]string, 0, len(v))
	for k := range v {
		out = append(out, k)
	}
	return out
}

// val safely formats a resolved field's value array for an error message
// without panicking when the field is nil.
func val(f field.IField) string {
	if f == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%v", f.GetValue())
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// countCards counts how many resolved fields are repeater cards by looking
// for the bracketed index suffix in the path's final segment.
func countCards(fieldsMap map[string]field.IField) int {
	// We accept any concrete fieldmap; just count entries whose name ends
	// with `]` since cards are named "[N]".
	count := 0
	for k := range fieldsMap {
		// Direct cards live at "Nested::[i]"; their inner fields live at
		// "Nested::[i]::Nested[i].field" — only the card-level path ends
		// with a `]` and has no further `::` after it.
		if endsWithCloseBracket(k) && !hasNestedAfterCloseBracket(k) {
			count++
		}
	}
	return count
}

// We can't import `field` package types here for FieldsMap iteration;
// instead, we accept a generic `any`.  But the FormResolutionResult uses a
// concrete map[string]field.IField so let's add an overload that just
// inspects path strings via a small adapter.
//
// (Kept verbose on purpose so the test code is readable without leaning on
// a separate helper package.)
func endsWithCloseBracket(s string) bool {
	if len(s) == 0 {
		return false
	}
	return s[len(s)-1] == ']'
}

func hasNestedAfterCloseBracket(s string) bool {
	// Look for "::" appearing AFTER the last "]"; if so this is an inner
	// field path, not a card path.
	last := -1
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ']' {
			last = i
			break
		}
	}
	if last < 0 {
		return false
	}
	for i := last + 1; i+1 < len(s); i++ {
		if s[i] == ':' && s[i+1] == ':' {
			return true
		}
	}
	return false
}
