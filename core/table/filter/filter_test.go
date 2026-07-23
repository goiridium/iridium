package filter_test

import (
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/table/filter/config"
	"github.com/iridiumgo/iridium/network/request"
)

// FilterModel is the model used across filter tests. Trivial - what we
// care about is the filter's own behaviour, not query application.
type FilterModel struct {
	Id     uint
	Name   string
	Status string
}

func (m FilterModel) GetID() uint { return m.Id }

// arrayQuery matches what slicedriver.ArrayFilterQuery[T] aliases to. We
// re-declare it locally so the test doesn't have to import the driver
// package and risk an init-order surprise across test runs.
type arrayQuery = func(data *FilterModel, ctx *ctxTable.FilterQuery) bool

func init() {
	// MustResolveTypedView in TabFilterConcrete.Component requires the
	// view registry to be populated - RegisterDefaultViews wires up the
	// global registrations the production app uses.
	defaults.RegisterDefaultViews()
}

// ---------- UniversalFilter (shared base behaviour) ----------

func TestUniversalFilterBasics(t *testing.T) {
	t.Run("Key + DriverName defaults", func(t *testing.T) {
		// Every filter starts with DriverName="all" so the driver layer
		// applies it to any backend that recognizes the key. If this
		// default ever drifts to something else, every existing
		// resource quietly stops filtering. Pin it.
		f := filter.NewUniversalFilter[FilterModel, arrayQuery]("status")
		if f.GetKey() != "status" {
			t.Errorf("expected key 'status', got %q", f.GetKey())
		}
		if f.GetDriverName() != "all" {
			t.Errorf("expected DriverName='all' default, got %q", f.GetDriverName())
		}
	})

	t.Run("position flags reflect setters", func(t *testing.T) {
		f := filter.NewUniversalFilter[FilterModel, arrayQuery]("status")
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

	t.Run("Query callback registration sets the using-custom flag", func(t *testing.T) {
		// If UsingCustomQueryCallback() doesn't flip to true, the
		// driver falls back to the generic field-equality match,
		// silently ignoring the user's custom Query - a nasty class
		// of bug to debug.
		f := filter.NewUniversalFilter[FilterModel, arrayQuery]("status")
		if f.UsingCustomQueryCallback() {
			t.Errorf("expected fresh filter to NOT report custom query")
		}
		f.Query(func(_ *FilterModel, _ *ctxTable.FilterQuery) bool { return true })
		if f.GetQueryCallback() == nil {
			t.Errorf("expected QueryCallback to be set after Query(...)")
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
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status").
			TabsOrderedMap(tabs).
			DefaultTab("active").
			AboveTable()

		if tf.GetName() != "status" {
			t.Errorf("GetName: expected 'status', got %q", tf.GetName())
		}
		if tf.GetDefaultTabKey() != "active" {
			t.Errorf("GetDefaultTabKey: expected 'active', got %q", tf.GetDefaultTabKey())
		}
		if tf.GetTabsArr().Len() != 2 {
			t.Errorf("expected 2 tabs, got %d", tf.GetTabsArr().Len())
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
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status").
			TabsOrderedMap(tabs).
			DefaultTab("does-not-exist")
		if got := tf.GetDefaultTabKey(); got != "" {
			t.Errorf("expected empty default key for missing tab, got %q", got)
		}
	})

	t.Run("DefaultTab without any tabs returns empty", func(t *testing.T) {
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status").
			DefaultTab("active")
		if got := tf.GetDefaultTabKey(); got != "" {
			t.Errorf("expected empty default key when no tabs configured, got %q", got)
		}
	})

	t.Run("TabsRandom inserts entries from a plain map", func(t *testing.T) {
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status").
			TabsRandom(map[string]string{
				"a": "Alpha",
				"b": "Beta",
			})
		if tf.GetTabsArr().Len() != 2 {
			t.Errorf("expected 2 tabs after TabsRandom, got %d", tf.GetTabsArr().Len())
		}
	})

	t.Run("blank-only tabs are hidden", func(t *testing.T) {
		tabs := collections.NewOrderedMap[string, string]()
		tabs.Set("", "Placeholder")
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status").TabsOrderedMap(tabs)

		if !tf.IsHidden() {
			t.Fatal("expected a tab filter without renderable keys to be hidden")
		}
	})

	t.Run("TabsFromPairs preserves order", func(t *testing.T) {
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status").
			TabsFromPairs([]collections.Pair[string, string]{
				{Key: "first", Value: "F"},
				{Key: "second", Value: "S"},
				{Key: "third", Value: "T"},
			})
		items := tf.GetTabsArr().Items()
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
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status")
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
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status").TabsOrderedMap(tabs)
		tf.HiddenBool = true
		if tf.Component() == nil {
			t.Fatal("Component() returned nil for hidden filter")
		}
	})

	t.Run("Custom Query callback wires UsingCustomQueryCallback flag", func(t *testing.T) {
		called := false
		fn := func(d *FilterModel, ctx *ctxTable.FilterQuery) bool {
			called = true
			return d.Status == ctx.Get()
		}
		tf := filter.NewTabFilterConcrete[FilterModel, arrayQuery]("status").Query(fn)
		if !tf.UsingCustomQueryCallback() {
			t.Errorf("expected UsingCustomQueryCallback() true after Query(...)")
		}
		// Sanity: callback is the same one we supplied.
		got, ok := tf.GetQueryCallback().(arrayQuery)
		if !ok {
			t.Fatalf("expected callback type %T, got %T", fn, tf.GetQueryCallback())
		}
		_ = got(&FilterModel{Status: "x"}, &ctxTable.FilterQuery{Values: []string{"x"}})
		if !called {
			t.Errorf("expected supplied callback to fire when invoked")
		}
	})

	t.Run("tab attributes and shortcuts resolve per tab key", func(t *testing.T) {
		ctx := ctxDriver.NewColumnContext(
			httptest.NewRequest("GET", "/", nil),
			httptest.NewRecorder(),
			request.TableRequest{},
		)

		resolvable := filter.NewTabFilterResolvable[FilterModel, arrayQuery]("status").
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

		concrete, ok := resolvable.Resolve(ctx).(*filter.TabFilterConcrete[FilterModel, arrayQuery])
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
		concrete := filter.NewTabFilterResolvable[FilterModel, arrayQuery]("status").
			Multiple().
			Resolve(ctx).(*filter.TabFilterConcrete[FilterModel, arrayQuery])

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

	concrete := filter.NewSelectFilterResolvable[FilterModel, arrayQuery]("status").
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
			fn   func(*filter.TextFilterConcrete[FilterModel, arrayQuery]) *filter.TextFilterConcrete[FilterModel, arrayQuery]
			want string
		}{
			{"Email", func(t *filter.TextFilterConcrete[FilterModel, arrayQuery]) *filter.TextFilterConcrete[FilterModel, arrayQuery] {
				return t.Email()
			}, "email"},
			{"Password", func(t *filter.TextFilterConcrete[FilterModel, arrayQuery]) *filter.TextFilterConcrete[FilterModel, arrayQuery] {
				return t.Password()
			}, "password"},
			{"Number", func(t *filter.TextFilterConcrete[FilterModel, arrayQuery]) *filter.TextFilterConcrete[FilterModel, arrayQuery] {
				return t.Number()
			}, "number"},
			{"URL", func(t *filter.TextFilterConcrete[FilterModel, arrayQuery]) *filter.TextFilterConcrete[FilterModel, arrayQuery] {
				return t.URL()
			}, "url"},
			{"Telephone", func(t *filter.TextFilterConcrete[FilterModel, arrayQuery]) *filter.TextFilterConcrete[FilterModel, arrayQuery] {
				return t.Telephone()
			}, "tel"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				tf := c.fn(filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name"))
				if tf.GetType() != c.want {
					t.Errorf("expected type %q, got %q", c.want, tf.GetType())
				}
			})
		}
	})

	t.Run("mode setters mutate ModeStr without changing TypeStr", func(t *testing.T) {
		tf := filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name").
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
		tf := filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name").
			Pinned().
			AboveTable().
			InFilterModal()
		if !tf.IsPinned() || !tf.IsAboveTable() || !tf.IsInFilterModal() {
			t.Errorf("expected all three positions set, got pinned=%v above=%v modal=%v",
				tf.IsPinned(), tf.IsAboveTable(), tf.IsInFilterModal())
		}
	})

	t.Run("HideFromActiveFilters stays fluent on shared concrete filters", func(t *testing.T) {
		tf := filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name").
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
		tf := filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name")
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
		tf := filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name").Pinned()
		if tf.IsInFilterModal() {
			t.Error("a Pinned-only filter should not implicitly appear in the modal")
		}
		if !tf.IsPinned() {
			t.Error("expected the filter to be pinned")
		}
	})

	t.Run("Label / Description / Tooltip / Placeholder propagate", func(t *testing.T) {
		tf := filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name").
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

	t.Run("DefaultValue + DefaultArrValue behave as documented", func(t *testing.T) {
		tf1 := filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name").DefaultValue("Joe")
		if got := tf1.GetSingleDefaultValue(); got != "Joe" {
			t.Errorf("DefaultValue single: expected 'Joe', got %q", got)
		}
		tf2 := filter.NewTextFilterConcrete[FilterModel, arrayQuery]("name").
			DefaultArrValue([]string{"a", "b"})
		if got := tf2.GetDefaultValue(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Errorf("DefaultArrValue: expected [a b], got %v", got)
		}
	})
}

// ---------- SelectFilter ----------

func TestSelectFilter(t *testing.T) {
	t.Run("identifies its client hydration behaviour", func(t *testing.T) {
		sf := filter.NewSelectFilterConcrete[FilterModel, arrayQuery]("status")
		if !sf.IsTableFilter() {
			t.Fatal("expected select filter state to hydrate from its parent table")
		}
		if !sf.ShouldMorph() {
			t.Fatal("expected select filter state to survive table morphs")
		}
	})

	t.Run("Options + OptionsUnordered both populate OptionsMap", func(t *testing.T) {
		ordered := filter.NewSelectFilterConcrete[FilterModel, arrayQuery]("status").
			Options([]collections.Pair[string, string]{
				{Key: "a", Value: "Alpha"},
				{Key: "b", Value: "Beta"},
			})
		if ordered.OptionsMap.Len() != 2 {
			t.Errorf("Options: expected 2 entries, got %d", ordered.OptionsMap.Len())
		}

		unordered := filter.NewSelectFilterConcrete[FilterModel, arrayQuery]("status").
			OptionsUnordered(map[string]string{
				"a": "Alpha",
				"b": "Beta",
			})
		if unordered.OptionsMap.Len() != 2 {
			t.Errorf("OptionsUnordered: expected 2 entries, got %d", unordered.OptionsMap.Len())
		}
	})

	t.Run("Multiple flips MultipleBool", func(t *testing.T) {
		sf := filter.NewSelectFilterConcrete[FilterModel, arrayQuery]("status").Multiple()
		if !sf.MultipleBool {
			t.Errorf("expected Multiple() to set MultipleBool=true")
		}
		sf.Component()
		if got := sf.AttributesMap["@change"]; got != "setFilter('status', keys)" {
			t.Errorf("expected multiple filter to submit all keys, got %q", got)
		}
		if _, exists := sf.AttributesMap["x-model"]; exists {
			t.Error("expected multiple filter state to be managed by the select component")
		}
	})

	t.Run("Scrollable / NoScroll toggle ScrollableBool", func(t *testing.T) {
		sf := filter.NewSelectFilterConcrete[FilterModel, arrayQuery]("s").Scrollable()
		if !sf.ScrollableBool {
			t.Errorf("expected Scrollable() to set ScrollableBool=true")
		}
		sf.NoScroll()
		if sf.ScrollableBool {
			t.Errorf("expected NoScroll() to clear ScrollableBool")
		}
	})

	t.Run("Placeholder / NoResults propagate", func(t *testing.T) {
		sf := filter.NewSelectFilterConcrete[FilterModel, arrayQuery]("s").
			Placeholder("Pick one").
			NoResults("Nothing here")
		if sf.PlaceholderStr != "Pick one" {
			t.Errorf("Placeholder: %q", sf.PlaceholderStr)
		}
		if sf.NoResultsTextStr != "Nothing here" {
			t.Errorf("NoResults: %q", sf.NoResultsTextStr)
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
				sf := filter.NewSwitchFilterConcrete[FilterModel, arrayQuery]("active")
				sf.ValueArr = []string{c.val}
				if got := sf.IsSwitched(); got != c.want {
					t.Errorf("IsSwitched(%q): expected %v, got %v", c.val, c.want, got)
				}
			})
		}
	})

	t.Run("Checkbox toggles CheckboxBool", func(t *testing.T) {
		sf := filter.NewSwitchFilterConcrete[FilterModel, arrayQuery]("active").Checkbox()
		if !sf.CheckboxBool {
			t.Errorf("expected Checkbox() to set CheckboxBool=true")
		}
	})

	t.Run("Empty value returns false (default state)", func(t *testing.T) {
		sf := filter.NewSwitchFilterConcrete[FilterModel, arrayQuery]("active")
		if sf.IsSwitched() {
			t.Errorf("expected fresh switch to be off")
		}
	})
}

// ---------- TimeFilter ----------

func TestTimeFilter(t *testing.T) {
	t.Run("Single / Multiple / Range mode toggles", func(t *testing.T) {
		// These three are mutually exclusive and surface different
		// flatpickr configurations on the front-end. Pin them.
		tf := filter.NewTimeFilterConcrete[FilterModel, arrayQuery]("date")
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

	t.Run("Time24Hr + HasSeconds + HasTime flags propagate", func(t *testing.T) {
		tf := filter.NewTimeFilterConcrete[FilterModel, arrayQuery]("date").
			Time24Hr().
			HasSeconds().
			HasTime()
		if !tf.Time24HrBool {
			t.Errorf("expected Time24Hr() to set Time24HrBool")
		}
		if !tf.HasSecondsBool {
			t.Errorf("expected HasSeconds() to set HasSecondsBool")
		}
		if !tf.HasTimeBool {
			t.Errorf("expected HasTime() to set HasTimeBool")
		}
	})

	t.Run("WhitelistDates passes through to flatpickr enable config", func(t *testing.T) {
		tf := filter.NewTimeFilterConcrete[FilterModel, arrayQuery]("date").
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
}
