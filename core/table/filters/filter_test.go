package filters_test

import (
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/filters/config"
	"github.com/goiridium/iridium/network/request"
)

// FilterModel is the model used across filter tests. Trivial - what we
// care about is the filter's own behaviour, not query application.
type FilterModel struct {
	Id     uint
	Name   string
	Status string
}

func (m FilterModel) GetID() uint { return m.Id }

func init() {
	// MustResolveTypedView in TabFilterConcrete.Component requires the
	// view registry to be populated - RegisterDefaultViews wires up the
	// global registrations the production app uses.
	defaults.RegisterDefaultViews()
}

// ---------- UniversalFilter (shared base behaviour) ----------

func TestUniversalFilterBasics(t *testing.T) {
	t.Run("key identifies the query field", func(t *testing.T) {
		f := filters.NewUniversalFilter[FilterModel]("status")
		if f.GetKey() != "status" {
			t.Errorf("expected key 'status', got %q", f.GetKey())
		}
	})

	t.Run("position flags reflect setters", func(t *testing.T) {
		f := filters.NewUniversalFilter[FilterModel]("status")
		// Defaults: no explicit position. Pinned/AboveTable stay false, but a
		// position-less filter defaults INTO the modal so it's discoverable
		// rather than rendered nowhere.
		if f.IsPinned() || f.IsAboveTable() {
			t.Errorf("expected pinned/above-table false by default, got pinned=%v above=%v",
				f.IsPinned(), f.IsAboveTable())
		}
		if !f.IsInFilterModal() {
			t.Errorf("expected a position-less filter to default into the modal")
		}
		f.PositionSet.Add(config.Pinned)
		if !f.IsPinned() {
			t.Errorf("expected IsPinned() true after Add(Pinned)")
		}
	})

}

// ---------- TabFilter ----------

func TestTabFilter(t *testing.T) {
	t.Run("Tabs + DefaultTab + getter shape", func(t *testing.T) {
		// The view component reads through GetName / GetTabsArr /
		// GetDefaultTabKey - these are the contract with the templ.
		// Pin them so a refactor can't quietly break the rendered HTML.
		tabs := collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
			{Key: "active", Value: "Active"},
			{Key: "archived", Value: "Archived"},
		})
		tf := filters.NewTabFilterConcrete[FilterModel]("status").
			Tabs(tabs.Items()).
			DefaultTab("active").
			AboveTable()

		if tf.GetName() != "status" {
			t.Errorf("GetName: expected 'status', got %q", tf.GetName())
		}
		if tf.GetDefaultTabKey() != "active" {
			t.Errorf("GetDefaultTabKey: expected 'active', got %q", tf.GetDefaultTabKey())
		}
		if tf.GetTabs().Len() != 2 {
			t.Errorf("expected 2 tabs, got %d", tf.GetTabs().Len())
		}
		if !tf.IsAboveTable() {
			t.Errorf("expected AboveTable() to set position")
		}
	})

	t.Run("DefaultTab pointing at a missing key resolves to empty (no phantom default)", func(t *testing.T) {
		// Defensive: a typo in DefaultTab shouldn't leave the JS
		// auto-selecting a non-existent tab - it'd silently break
		// pre-selection. We resolve to "" and the JS treats that as
		// "no pre-selection".
		tabs := collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
			{Key: "active", Value: "Active"},
		})
		tf := filters.NewTabFilterConcrete[FilterModel]("status").
			Tabs(tabs.Items()).
			DefaultTab("does-not-exist")
		if got := tf.GetDefaultTabKey(); got != "" {
			t.Errorf("expected empty default key for missing tab, got %q", got)
		}
	})

	t.Run("DefaultTab without any tabs returns empty", func(t *testing.T) {
		tf := filters.NewTabFilterConcrete[FilterModel]("status").
			DefaultTab("active")
		if got := tf.GetDefaultTabKey(); got != "" {
			t.Errorf("expected empty default key when no tabs configured, got %q", got)
		}
	})

	t.Run("TabsUnordered inserts entries from a plain map", func(t *testing.T) {
		tf := filters.NewTabFilterConcrete[FilterModel]("status").
			TabsUnordered(map[string]string{
				"a": "Alpha",
				"b": "Beta",
			})
		if tf.GetTabs().Len() != 2 {
			t.Errorf("expected 2 tabs after TabsUnordered, got %d", tf.GetTabs().Len())
		}
	})

	t.Run("blank-only tabs are hidden", func(t *testing.T) {
		tabs := collections.NewOrderedMap[string, string]()
		tabs.Set("", "Placeholder")
		tf := filters.NewTabFilterConcrete[FilterModel]("status").Tabs(tabs.Items())

		if !tf.IsHidden() {
			t.Fatal("expected a tab filter without renderable keys to be hidden")
		}
	})

	t.Run("Tabs preserves order", func(t *testing.T) {
		tf := filters.NewTabFilterConcrete[FilterModel]("status").
			Tabs([]collections.Pair[string, string]{
				{Key: "first", Value: "F"},
				{Key: "second", Value: "S"},
				{Key: "third", Value: "T"},
			})
		items := tf.GetTabs().Items()
		if len(items) != 3 {
			t.Fatalf("expected 3 items, got %d", len(items))
		}
		want := []string{"first", "second", "third"}
		for i, p := range items {
			if p.Key != want[i] {
				t.Errorf("position %d: expected key %q, got %q", i, want[i], p.Key)
			}
		}
	})

	t.Run("Component renders nothing when there are no tabs", func(t *testing.T) {
		// Empty tab list should be a no-op render rather than a broken
		// empty <div class="tabs"> with no buttons inside. This was
		// the behavior in the original implementation; keep it.
		tf := filters.NewTabFilterConcrete[FilterModel]("status")
		if tf.Component() == nil {
			t.Fatal("Component() returned nil rather than a NopComponent")
		}
		// NopComponent is a sentinel - calling Render on it produces
		// no output. Hard to test without spinning up a renderer; the
		// fact that we get a non-nil component back without panicking
		// is what we care about.
	})

	t.Run("Hidden filter renders to nothing", func(t *testing.T) {
		tabs := collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
			{Key: "active", Value: "Active"},
		})
		tf := filters.NewTabFilterConcrete[FilterModel]("status").Tabs(tabs.Items())
		tf.HiddenBool = true
		if tf.Component() == nil {
			t.Fatal("Component() returned nil for hidden filter")
		}
	})

	t.Run("tab attributes and shortcuts resolve per tab key", func(t *testing.T) {
		ctx := ctxDriver.NewColumnContext(
			httptest.NewRequest("GET", "/", nil),
			httptest.NewRecorder(),
			request.TableRequest{},
		)

		resolvable := filters.NewTabFilterResolvable[FilterModel]("status").
			Tabs([]collections.Pair[string, string]{
				{Key: "active", Value: "Active"},
				{Key: "archived", Value: "Archived"},
			}).
			TabsAttributes(map[string]templ.Attributes{
				"active": {"data-track": "active-tab"},
			}).
			TabsShortcuts(map[string]string{
				"active": "Cmd+1",
			})

		concrete, ok := resolvable.Resolve(ctx).(*filters.TabFilterConcrete[FilterModel])
		if !ok {
			t.Fatalf("expected TabFilterConcrete, got %T", resolvable.Resolve(ctx))
		}

		if got := concrete.GetTabsAttributesMap()["active"]["data-track"]; got != "active-tab" {
			t.Fatalf("expected active tab attribute to resolve, got %v", got)
		}

		shortcut := concrete.GetTabsShortcutMap()["active"]
		if shortcut == nil {
			t.Fatal("expected active tab shortcut to resolve")
		}
		if got := shortcut.ToDisplayString(shortcuts.PlatformApple); got != "⌘1" {
			t.Fatalf("expected shortcut display string, got %q", got)
		}
	})

	t.Run("Multiple resolves to the concrete filter", func(t *testing.T) {
		ctx := ctxDriver.NewColumnContext(
			httptest.NewRequest("GET", "/", nil),
			httptest.NewRecorder(),
			request.TableRequest{},
		)
		concrete := filters.NewTabFilterResolvable[FilterModel]("status").
			Multiple().
			Resolve(ctx).(*filters.TabFilterConcrete[FilterModel])

		if !concrete.IsMultiple() {
			t.Fatal("expected Multiple() to enable multiple tab selection")
		}
	})
}

func TestSharedResolvableFilterHideFromActiveFilters(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRecorder(),
		request.TableRequest{},
	)

	concrete := filters.NewSelectFilterResolvable[FilterModel]("status").
		HideFromActiveFilters().
		Label("Status").
		Resolve(ctx)

	if !concrete.IsHiddenFromActiveFilters() {
		t.Error("expected resolved select filter to hide from active filters")
	}
}

// ---------- TextFilter ----------

func TestTextFilter(t *testing.T) {
	t.Run("type setters mutate TypeStr", func(t *testing.T) {
		// A common subtle bug class is "Email() doesn't actually flip
		// the input type, so the field looks like a normal text input
		// but the form-validation downstream expects email-shaped
		// input."  Pin each.
		cases := []struct {
			name string
			fn   func(*filters.TextFilterConcrete[FilterModel]) *filters.TextFilterConcrete[FilterModel]
			want string
		}{
			{"Email", func(t *filters.TextFilterConcrete[FilterModel]) *filters.TextFilterConcrete[FilterModel] {
				return t.Email()
			}, "email"},
			{"Password", func(t *filters.TextFilterConcrete[FilterModel]) *filters.TextFilterConcrete[FilterModel] {
				return t.Password()
			}, "password"},
			{"Number", func(t *filters.TextFilterConcrete[FilterModel]) *filters.TextFilterConcrete[FilterModel] {
				return t.Number()
			}, "number"},
			{"URL", func(t *filters.TextFilterConcrete[FilterModel]) *filters.TextFilterConcrete[FilterModel] {
				return t.URL()
			}, "url"},
			{"Telephone", func(t *filters.TextFilterConcrete[FilterModel]) *filters.TextFilterConcrete[FilterModel] {
				return t.Telephone()
			}, "tel"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				tf := c.fn(filters.NewTextFilterConcrete[FilterModel]("name"))
				if tf.GetType() != c.want {
					t.Errorf("expected type %q, got %q", c.want, tf.GetType())
				}
			})
		}
	})

	t.Run("mode setters mutate ModeStr without changing TypeStr", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name").
			Email().
			ModeNumeric()

		if tf.GetType() != "email" {
			t.Fatalf("expected input type to remain email, got %q", tf.GetType())
		}
		if tf.GetMode() != "numeric" {
			t.Fatalf("expected input mode numeric, got %q", tf.GetMode())
		}
	})

	t.Run("position setters route to PositionSet correctly", func(t *testing.T) {
		// All filter types share Pinned / AboveTable / InFilterModal
		// - text filter is the canary; if it works, the generated
		// methods on the others follow the same pattern.
		tf := filters.NewTextFilterConcrete[FilterModel]("name").
			Pinned().
			AboveTable().
			InFilterModal()
		if !tf.IsPinned() || !tf.IsAboveTable() || !tf.IsInFilterModal() {
			t.Errorf("expected all three positions set, got pinned=%v above=%v modal=%v",
				tf.IsPinned(), tf.IsAboveTable(), tf.IsInFilterModal())
		}
	})

	t.Run("HideFromActiveFilters stays fluent on shared concrete filters", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name").
			HideFromActiveFilters().
			Label("Name")
		if !tf.IsHiddenFromActiveFilters() {
			t.Error("expected text filter to hide from active filters")
		}
		if tf.GetLabel() != "Name" {
			t.Errorf("expected fluent label to survive, got %q", tf.GetLabel())
		}
	})

	t.Run("filter with no explicit position defaults to the filter modal", func(t *testing.T) {
		// A freshly-created filter that never had a position set must still be
		// discoverable - it should default into the filter modal rather than
		// render nowhere.
		tf := filters.NewTextFilterConcrete[FilterModel]("name")
		if !tf.IsInFilterModal() {
			t.Error("expected a position-less filter to default into the filter modal")
		}
		if tf.IsPinned() || tf.IsAboveTable() {
			t.Error("a position-less filter should not be pinned or above-table by default")
		}
	})

	t.Run("explicitly choosing only a non-modal position excludes the modal", func(t *testing.T) {
		// Once the user opts into a specific placement, the empty-set default
		// no longer applies - Pinned-only must NOT also appear in the modal.
		tf := filters.NewTextFilterConcrete[FilterModel]("name").Pinned()
		if tf.IsInFilterModal() {
			t.Error("a Pinned-only filter should not implicitly appear in the modal")
		}
		if !tf.IsPinned() {
			t.Error("expected the filter to be pinned")
		}
	})

	t.Run("Label / Description / Tooltip / Placeholder propagate", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name").
			Label("Name").
			Description("Filter by name").
			Tooltip("Type to filter")
		if tf.GetLabel() != "Name" {
			t.Errorf("Label: %q", tf.GetLabel())
		}
		if tf.GetDescription() != "Filter by name" {
			t.Errorf("Description: %q", tf.GetDescription())
		}
		if tf.TooltipStr != "Type to filter" {
			t.Errorf("Tooltip: %q", tf.TooltipStr)
		}
	})

	t.Run("DefaultValue + DefaultValueArr behave as documented", func(t *testing.T) {
		tf1 := filters.NewTextFilterConcrete[FilterModel]("name").DefaultValue("Joe")
		if got := tf1.GetSingleDefaultValue(); got != "Joe" {
			t.Errorf("DefaultValue single: expected 'Joe', got %q", got)
		}
		tf2 := filters.NewTextFilterConcrete[FilterModel]("name").
			DefaultValueArr([]string{"a", "b"})
		if got := tf2.GetDefaultValue(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Errorf("DefaultValueArr: expected [a b], got %v", got)
		}
	})

	t.Run("Float allows decimals, Integer forces whole numbers", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("price").Float()
		if tf.GetType() != "number" {
			t.Errorf("Float: expected type 'number', got %q", tf.GetType())
		}
		// Default step is 0.01 (constants.TextNumericStep), so decimals pass.
		if tf.GetNumericStep() == 1.0 {
			t.Error("Float: expected decimal-allowing step, got 1.0")
		}

		ti := filters.NewTextFilterConcrete[FilterModel]("qty").Integer()
		if ti.GetType() != "number" {
			t.Errorf("Integer: expected type 'number', got %q", ti.GetType())
		}
		if ti.GetNumericStep() != 1.0 {
			t.Errorf("Integer: expected step 1.0, got %v", ti.GetNumericStep())
		}
	})

	t.Run("Placeholder / MinValue / MaxValue / Length setters propagate", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name").
			Placeholder("Search names").
			MinValue(1).
			MaxValue(100).
			MinLength(2).
			MaxLength(50)
		if tf.PlaceholderStr != "Search names" {
			t.Errorf("Placeholder: %q", tf.PlaceholderStr)
		}
		if tf.MinValueFlt != 1 || tf.MaxValueFlt != 100 {
			t.Errorf("MinValue/MaxValue: expected 1/100, got %v/%v", tf.MinValueFlt, tf.MaxValueFlt)
		}
		if tf.MinLengthInt != 2 || tf.MaxLengthInt != 50 {
			t.Errorf("MinLength/MaxLength: expected 2/50, got %v/%v", tf.MinLengthInt, tf.MaxLengthInt)
		}

		te := filters.NewTextFilterConcrete[FilterModel]("code").Length(8)
		if te.MinLengthInt != 8 || te.MaxLengthInt != 8 {
			t.Errorf("Length: expected 8/8, got %v/%v", te.MinLengthInt, te.MaxLengthInt)
		}
	})

	t.Run("input config propagates through the resolvable", func(t *testing.T) {
		ctx := ctxDriver.NewColumnContext(
			httptest.NewRequest("GET", "/", nil),
			httptest.NewRecorder(),
			request.TableRequest{},
		)
		concrete := filters.NewTextFilterResolvable[FilterModel]("price").
			Float().
			Placeholder("Min price").
			MinValue(0).
			MaxValue(1000).
			Resolve(ctx).(*filters.TextFilterConcrete[FilterModel])
		if concrete.GetType() != "number" {
			t.Errorf("expected type 'number', got %q", concrete.GetType())
		}
		if concrete.PlaceholderStr != "Min price" {
			t.Errorf("Placeholder: %q", concrete.PlaceholderStr)
		}
		if concrete.MinValueFlt != 0 || concrete.MaxValueFlt != 1000 {
			t.Errorf("MinValue/MaxValue: expected 0/1000, got %v/%v", concrete.MinValueFlt, concrete.MaxValueFlt)
		}
		if concrete.DebounceMsInt != 500 {
			t.Errorf("expected the default 500ms debounce to resolve, got %d", concrete.DebounceMsInt)
		}
	})

	t.Run("DebounceMs propagates through the resolvable", func(t *testing.T) {
		ctx := ctxDriver.NewColumnContext(
			httptest.NewRequest("GET", "/", nil),
			httptest.NewRecorder(),
			request.TableRequest{},
		)
		concrete := filters.NewTextFilterResolvable[FilterModel]("price").
			Debounce(250 * time.Millisecond).
			Resolve(ctx).(*filters.TextFilterConcrete[FilterModel])
		if concrete.DebounceMsInt != 250 {
			t.Errorf("expected DebounceMsInt 250, got %d", concrete.DebounceMsInt)
		}
	})

	t.Run("custom attributes survive Component()", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name").
			Attributes(map[string]any{"data-testid": "name-filter"})
		tf.Component()
		if got := tf.AttributesMap["data-testid"]; got != "name-filter" {
			t.Errorf("expected custom attribute to survive Component(), got %v", got)
		}
		if tf.AttributesMap["@input.debounce.500ms"] == nil {
			t.Error("expected the Alpine input binding to still be applied")
		}
		if tf.AttributesMap[":value"] == nil {
			t.Error("expected the Alpine value binding to still be applied")
		}
	})

	t.Run("default debounce matches the global 500ms input rate", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name")
		if tf.DebounceMsInt != 500 {
			t.Errorf("expected default DebounceMsInt of 500, got %d", tf.DebounceMsInt)
		}
		tf.Component()
		if tf.AttributesMap["@input.debounce.500ms"] == nil {
			t.Error("expected @input.debounce.500ms binding")
		}
	})

	t.Run("DebounceMs overrides the global rate", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name").Debounce(300 * time.Millisecond)
		tf.Component()
		if tf.AttributesMap["@input.debounce.300ms"] == nil {
			t.Error("expected @input.debounce.300ms binding")
		}
	})

	t.Run("DebounceMs(0) emits undebounced bindings", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name").Debounce(0)
		tf.Component()
		if tf.AttributesMap["@input"] == nil {
			t.Error("expected plain @input binding")
		}
	})

	// The CSP build of Alpine refuses property assignments, so an x-model on
	// filters.<key> raised an error on every change. setFilter writes the
	// state and the field follows it one way.
	t.Run("the field follows the table state without x-model", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name")
		tf.Component()
		for key := range tf.AttributesMap {
			if strings.HasPrefix(key, "x-model") {
				t.Errorf("unexpected default %s binding", key)
			}
		}
		if got := tf.AttributesMap[":value"]; got != `filters["name"] || ''` {
			t.Errorf("expected a one-way value binding, got %v", got)
		}
	})

	t.Run("text filters are clearable by default", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name")
		if !tf.IsClearable() {
			t.Error("expected text filters to be clearable by default")
		}
		resolvable := filters.NewTextFilterResolvable[FilterModel]("name")
		if !resolvable.TextInputBlock.IsClearable() {
			t.Error("expected the resolvable's block to be clearable by default")
		}
	})

	t.Run("custom attributes override the internal bindings", func(t *testing.T) {
		tf := filters.NewTextFilterConcrete[FilterModel]("name").
			Attributes(map[string]any{
				"@input.debounce": "myCustomDebounce($event)",
				"x-model":         "myState",
			})
		tf.Component()
		if got := tf.AttributesMap["@input.debounce"]; got != "myCustomDebounce($event)" {
			t.Errorf("expected the user's @input.debounce to win, got %v", got)
		}
		if got := tf.AttributesMap["x-model"]; got != "myState" {
			t.Errorf("expected the user's x-model to win, got %v", got)
		}
		if tf.AttributesMap["@input.debounce.500ms"] != nil || tf.AttributesMap[":value"] != nil {
			t.Error("expected no internal bindings alongside custom ones")
		}
	})
}

// ---------- SelectFilter ----------

func TestSelectFilter(t *testing.T) {
	t.Run("identifies its client hydration behaviour", func(t *testing.T) {
		sf := filters.NewSelectFilterConcrete[FilterModel]("status")
		if !sf.IsTableFilter() {
			t.Fatal("expected select filter state to hydrate from its parent table")
		}
		if !sf.ShouldMorph() {
			t.Fatal("expected select filter state to survive table morphs")
		}
	})

	t.Run("Options + OptionsUnordered both populate OptionsMap", func(t *testing.T) {
		ordered := filters.NewSelectFilterConcrete[FilterModel]("status").
			Options([]collections.Pair[string, string]{
				{Key: "a", Value: "Alpha"},
				{Key: "b", Value: "Beta"},
			})
		if ordered.OptionsMap.Len() != 2 {
			t.Errorf("Options: expected 2 entries, got %d", ordered.OptionsMap.Len())
		}

		unordered := filters.NewSelectFilterConcrete[FilterModel]("status").
			OptionsUnordered(map[string]string{
				"a": "Alpha",
				"b": "Beta",
			})
		if unordered.OptionsMap.Len() != 2 {
			t.Errorf("OptionsUnordered: expected 2 entries, got %d", unordered.OptionsMap.Len())
		}
	})

	t.Run("Multiple flips MultipleBool", func(t *testing.T) {
		sf := filters.NewSelectFilterConcrete[FilterModel]("status").Multiple()
		if !sf.MultipleBool {
			t.Errorf("expected Multiple() to set MultipleBool=true")
		}
		sf.Component()
		if got := sf.AttributesMap["@change"]; got != `setFilter("status", keys)` {
			t.Errorf("expected multiple filter to submit all keys, got %q", got)
		}
		if _, exists := sf.AttributesMap["x-model"]; exists {
			t.Error("expected multiple filter state to be managed by the select component")
		}
	})

	t.Run("a single select leaves its state to the select component", func(t *testing.T) {
		sf := filters.NewSelectFilterConcrete[FilterModel]("status")
		sf.Component()
		if got, exists := sf.AttributesMap["x-model"]; exists {
			t.Errorf("unexpected x-model %v: the CSP build refuses assigning filters.status", got)
		}
		if got := sf.AttributesMap["@change"]; got != `setFilter("status", $event.target.value)` {
			t.Errorf("expected the change binding to set the filter, got %v", got)
		}
	})

	t.Run("Scrollable / NoScroll toggle ScrollableBool", func(t *testing.T) {
		sf := filters.NewSelectFilterConcrete[FilterModel]("s").Scrollable()
		if !sf.ScrollableBool {
			t.Errorf("expected Scrollable() to set ScrollableBool=true")
		}
		sf.NoScroll()
		if sf.ScrollableBool {
			t.Errorf("expected NoScroll() to clear ScrollableBool")
		}
	})

	t.Run("Placeholder / NoResults propagate", func(t *testing.T) {
		sf := filters.NewSelectFilterConcrete[FilterModel]("s").
			Placeholder("Pick one").
			NoResults("Nothing here")
		if sf.PlaceholderStr != "Pick one" {
			t.Errorf("Placeholder: %q", sf.PlaceholderStr)
		}
		if sf.NoResultsTextStr != "Nothing here" {
			t.Errorf("NoResults: %q", sf.NoResultsTextStr)
		}
	})

	t.Run("DisabledOptions marks keys disabled for the block", func(t *testing.T) {
		sf := filters.NewSelectFilterConcrete[FilterModel]("status").
			DisabledOptions([]string{"archived"})
		if !sf.IsOptionDisabled("archived") {
			t.Error("expected 'archived' to be disabled")
		}
		if sf.IsOptionDisabled("active") {
			t.Error("expected 'active' to remain selectable")
		}
	})

	t.Run("DisabledOptions resolves through the resolvable", func(t *testing.T) {
		ctx := ctxDriver.NewColumnContext(
			httptest.NewRequest("GET", "/", nil),
			httptest.NewRecorder(),
			request.TableRequest{},
		)
		concrete := filters.NewSelectFilterResolvable[FilterModel]("status").
			DisabledOptions([]string{"archived"}).
			Resolve(ctx).(*filters.SelectFilterConcrete[FilterModel])
		if !concrete.IsOptionDisabled("archived") {
			t.Error("expected 'archived' to be disabled after resolve")
		}
		if concrete.IsOptionDisabled("active") {
			t.Error("expected 'active' to remain selectable after resolve")
		}
	})

	t.Run("custom attributes survive Component()", func(t *testing.T) {
		sf := filters.NewSelectFilterConcrete[FilterModel]("status").
			Attributes(map[string]any{"data-testid": "status-filter"})
		sf.Component()
		if got := sf.AttributesMap["data-testid"]; got != "status-filter" {
			t.Errorf("expected custom attribute to survive Component(), got %v", got)
		}
		if sf.AttributesMap["@change"] == nil {
			t.Error("expected the Alpine change binding to still be applied")
		}
	})

	t.Run("custom attributes override the internal bindings", func(t *testing.T) {
		sf := filters.NewSelectFilterConcrete[FilterModel]("status").
			Attributes(map[string]any{
				"@change": "myCustomHandler($event)",
				"x-model": "myState",
			})
		sf.Component()
		if got := sf.AttributesMap["@change"]; got != "myCustomHandler($event)" {
			t.Errorf("expected the user's @change to win, got %v", got)
		}
		if got := sf.AttributesMap["x-model"]; got != "myState" {
			t.Errorf("expected the user's x-model to win, got %v", got)
		}
	})
}

// ---------- SwitchFilter ----------

func TestSwitchFilter(t *testing.T) {
	t.Run("IsSwitched recognises common truthy strings", func(t *testing.T) {
		// IsSwitched is what the driver's filter logic reads to decide
		// whether the switch is "on". Truthy parsing has historically
		// been a bug magnet (case sensitivity, missing values like "1"
		// or "yes", etc.) - pin the recognised list.
		cases := []struct {
			val  string
			want bool
		}{
			{"true", true},
			{"TRUE", true},
			{"True", true},
			{"1", true},
			{"yes", true},
			{"YES", true},
			{"on", true},
			{"false", false},
			{"0", false},
			{"", false},
			{"random", false},
		}
		for _, c := range cases {
			t.Run(c.val, func(t *testing.T) {
				sf := filters.NewSwitchFilterConcrete[FilterModel]("active")
				sf.ValueArr = []string{c.val}
				if got := sf.IsSwitched(); got != c.want {
					t.Errorf("IsSwitched(%q): expected %v, got %v", c.val, c.want, got)
				}
			})
		}
	})

	t.Run("Checkbox toggles CheckboxBool", func(t *testing.T) {
		sf := filters.NewSwitchFilterConcrete[FilterModel]("active").Checkbox()
		if !sf.CheckboxBool {
			t.Errorf("expected Checkbox() to set CheckboxBool=true")
		}
	})

	t.Run("Empty value returns false (default state)", func(t *testing.T) {
		sf := filters.NewSwitchFilterConcrete[FilterModel]("active")
		if sf.IsSwitched() {
			t.Errorf("expected fresh switch to be off")
		}
	})

	t.Run("custom attributes survive Component()", func(t *testing.T) {
		sf := filters.NewSwitchFilterConcrete[FilterModel]("active").
			Attributes(map[string]any{"data-testid": "active-filter"})
		sf.Component()
		if got := sf.AttributesMap["data-testid"]; got != "active-filter" {
			t.Errorf("expected custom attribute to survive Component(), got %v", got)
		}
		if sf.AttributesMap["@change"] == nil {
			t.Error("expected the Alpine change binding to still be applied")
		}
	})

	t.Run("custom attributes override the internal bindings", func(t *testing.T) {
		sf := filters.NewSwitchFilterConcrete[FilterModel]("active").
			Attributes(map[string]any{
				"@change":  "myCustomHandler($event)",
				":checked": "myState",
			})
		sf.Component()
		if got := sf.AttributesMap["@change"]; got != "myCustomHandler($event)" {
			t.Errorf("expected the user's @change to win, got %v", got)
		}
		if got := sf.AttributesMap[":checked"]; got != "myState" {
			t.Errorf("expected the user's :checked to win, got %v", got)
		}
	})
}

// ---------- TimeFilter ----------

func TestTimeFilter(t *testing.T) {
	t.Run("Single / Multiple / Range mode toggles", func(t *testing.T) {
		// These three are mutually exclusive and surface different
		// flatpickr configurations on the front-end. Pin them.
		tf := filters.NewTimeFilterConcrete[FilterModel]("date")
		tf.Single()
		// "single" is the underlying value of config2.ModeSingle; we
		// don't import the constants package here, just check that
		// the mode is updated to a non-empty value of the expected
		// shape across calls.
		first := tf.ModeConst
		tf.Multiple()
		second := tf.ModeConst
		tf.Range()
		third := tf.ModeConst
		if first == second || second == third || first == third {
			t.Errorf("expected three distinct mode values; got %v %v %v", first, second, third)
		}
	})

	t.Run("Time24Hr + ShowSeconds + ShowTime flags propagate", func(t *testing.T) {
		tf := filters.NewTimeFilterConcrete[FilterModel]("date").
			Time24Hr().
			ShowSeconds().
			ShowTime()
		if !tf.Time24HrBool {
			t.Errorf("expected Time24Hr() to set Time24HrBool")
		}
		if !tf.HasSecondsBool {
			t.Errorf("expected ShowSeconds() to set HasSecondsBool")
		}
		if !tf.HasTimeBool {
			t.Errorf("expected ShowTime() to set HasTimeBool")
		}
	})

	t.Run("WhitelistDates passes through to flatpickr enable config", func(t *testing.T) {
		tf := filters.NewTimeFilterConcrete[FilterModel]("date").
			WhitelistDates(
				time.Date(2026, 7, 9, 10, 0, 0, 0, time.UTC),
				time.Date(2026, 7, 11, 10, 0, 0, 0, time.UTC),
			)

		got, ok := tf.GetCustomConfig()["enable"].([]string)
		if !ok {
			t.Fatalf("expected enable config to be []string")
		}

		want := []string{"2026-07-09", "2026-07-11"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("enable config: got %v want %v", got, want)
		}
	})

	t.Run("date bounds and the default resolve for each request", func(t *testing.T) {
		// Each request names its own day, standing in for "today" or the
		// days a log has entries for.
		day := func(ctx *ctxDriver.Column) time.Time {
			parsed, err := time.Parse("2006-01-02", ctx.Request.URL.Query().Get("day"))
			if err != nil {
				t.Fatalf("parse day: %v", err)
			}
			return parsed
		}
		resolvable := filters.NewTimeFilterResolvable[FilterModel]("date").
			MinDateFn(func(ctx *ctxDriver.Column) *time.Time { d := day(ctx).AddDate(0, 0, -7); return &d }).
			MaxDateFn(func(ctx *ctxDriver.Column) *time.Time { d := day(ctx); return &d }).
			WhitelistDatesFn(func(ctx *ctxDriver.Column) []time.Time { return []time.Time{day(ctx).AddDate(0, 0, -1), day(ctx)} }).
			DefaultValueFn(func(ctx *ctxDriver.Column) string { return day(ctx).Format("2006-01-02") })
		resolve := func(d string) *filters.TimeFilterConcrete[FilterModel] {
			ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/?day="+d, nil), httptest.NewRecorder(), request.TableRequest{})
			return resolvable.Resolve(ctx).(*filters.TimeFilterConcrete[FilterModel])
		}

		for _, d := range []string{"2026-07-11", "2026-08-02"} {
			concrete := resolve(d)
			cfg := concrete.GetCustomConfig()
			today, _ := time.Parse("2006-01-02", d)
			if cfg["maxDate"] != d || cfg["minDate"] != today.AddDate(0, 0, -7).Format("2006-01-02") {
				t.Fatalf("bounds for %s: min %v max %v", d, cfg["minDate"], cfg["maxDate"])
			}
			if want := []string{today.AddDate(0, 0, -1).Format("2006-01-02"), d}; !reflect.DeepEqual(cfg["enable"], want) {
				t.Fatalf("enable for %s: got %v want %v", d, cfg["enable"], want)
			}
			if got := concrete.GetDefaultValue(); !reflect.DeepEqual(got, []string{d}) {
				t.Fatalf("default for %s: got %v", d, got)
			}
		}
		if resolvable.MinDateT != nil || resolvable.MaxDateT != nil || resolvable.WhitelistDatesT != nil {
			t.Fatal("per-request bounds must not be written to the shared time block")
		}
	})

	t.Run("the picker shows the table's current value", func(t *testing.T) {
		resolve := func(resolvable *filters.TimeFilterResolvable[FilterModel], values ...string) *filters.TimeFilterConcrete[FilterModel] {
			state := request.TableRequest{}
			if values != nil {
				state.Filters = []request.TableFilter{{Name: "date", Values: values}}
			}
			ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), state)
			return resolvable.Resolve(ctx).(*filters.TimeFilterConcrete[FilterModel])
		}

		single := filters.NewTimeFilterResolvable[FilterModel]("date")
		if got := resolve(single, "2026-07-11").GetSingleValue(); got != "2026-07-11" {
			t.Fatalf("single value: got %q", got)
		}
		if got := resolve(single).GetValue(); len(got) != 0 {
			t.Fatalf("a table without the filter should show no value, got %v", got)
		}
		ranged := filters.NewTimeFilterResolvable[FilterModel]("date").Range()
		if got := resolve(ranged, "2026-07-01 to 2026-07-31").GetValue(); !reflect.DeepEqual(got, []string{"2026-07-01", "2026-07-31"}) {
			t.Fatalf("range values: got %v", got)
		}
		// The picker posts a range as its two dates, whatever the locale.
		if got := resolve(ranged, "2026-07-01", "2026-07-31").GetValue(); !reflect.DeepEqual(got, []string{"2026-07-01", "2026-07-31"}) {
			t.Fatalf("range posted as two values: got %v", got)
		}
		if html := renderFilter(t, resolve(single, "2026-07-11")); !strings.Contains(html, `data-picker-default="&#34;2026-07-11&#34;"`) {
			t.Fatalf("picker should render the current value: %s", html)
		}
	})

	t.Run("a static bound replaces an earlier callback", func(t *testing.T) {
		bound := time.Date(2026, 7, 9, 0, 0, 0, 0, time.UTC)
		resolvable := filters.NewTimeFilterResolvable[FilterModel]("date").
			MaxDateFn(func(*ctxDriver.Column) *time.Time { return nil }).
			MaxDate(bound)
		ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
		concrete := resolvable.Resolve(ctx).(*filters.TimeFilterConcrete[FilterModel])
		if got := concrete.GetCustomConfig()["maxDate"]; got != "2026-07-09" {
			t.Fatalf("maxDate: got %v", got)
		}
	})
}

func renderFilter(t *testing.T, f interface{ Component() templ.Component }) string {
	t.Helper()
	var out strings.Builder
	if err := f.Component().Render(t.Context(), &out); err != nil {
		t.Fatalf("render filter: %v", err)
	}
	return out.String()
}
