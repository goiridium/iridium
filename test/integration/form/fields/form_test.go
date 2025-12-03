package fields_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/arraydriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/iridium"
)

// ElementCheck defines expectations for the rendered HTML
type ElementCheck struct {
	Selector          string
	Attributes        map[string]string // Exact match for attributes (e.g., hx-post)
	MissingAttributes collections.Set[string]
	Classes           []string // specific Tailwind classes that must exist (order agnostic)
	Closest           string
	Text              string // Optional inner text check
}

type FormTestCase struct {
	Name   string
	Form   *form.FormDefinition[BasicModel]
	Checks []ElementCheck
}

// SharedSpecAdapters holds the functions to apply specific traits to a generic component C.
// If a field is nil, that test is skipped for the component.
type SharedSpecAdapters[C any] struct {
	// --- Live & Interaction ---
	Live       func(C) SharedMethods
	LiveFn     func(C, func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods
	Debounce   func(C, uint) SharedMethods
	DebounceFn func(C, func(ctx *context.FieldContext[BasicModel]) uint) SharedMethods

	// --- Validation ---
	Required func(C) SharedMethods

	// --- Attributes ---
	Attributes   func(C, templ.Attributes) SharedMethods
	AttributesFn func(C, func(ctx *context.FieldContext[BasicModel]) templ.Attributes) SharedMethods

	// --- State (Disabled/Readonly) ---
	Disabled   func(C) SharedMethods
	DisabledFn func(C, func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods
	ReadOnly   func(C) SharedMethods
	ReadOnlyFn func(C, func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods

	// --- Labels ---
	Label    func(C, string) SharedMethods
	LabelFn  func(C, func(ctx *context.FieldContext[BasicModel]) string) SharedMethods
	Inline   func(C) SharedMethods
	InlineFn func(C, func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods

	// --- Default Values ---
	DefaultValue      func(C, string) SharedMethods
	DefaultValueFn    func(C, func(ctx *context.FieldContext[BasicModel]) string) SharedMethods
	DefaultArrValue   func(C, []string) SharedMethods
	DefaultArrValueFn func(C, func(ctx *context.FieldContext[BasicModel]) []string) SharedMethods

	// --- Grid / Column Spans ---
	ColumnSpanFixed   func(C, int) SharedMethods
	ColumnSpanFixedFn func(C, func(ctx *context.FieldContext[BasicModel]) int) SharedMethods
	ColumnSpan        func(C, map[string]int) SharedMethods
	ColumnSpanFn      func(C, func(ctx *context.FieldContext[BasicModel]) map[string]int) SharedMethods
	ColumnSpanFull    func(C) SharedMethods

	// --- Lifecycle ---
	MutateStateBeforeFill func(C, func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error)) SharedMethods
}

func GenerateSharedSpecs[C any](
	componentName string,
	selector string,
	baseFactory func(name string) C,
	adapters SharedSpecAdapters[C],
) []FormTestCase {

	d := arraydriver.NewArrayDriver[BasicModel]([]BasicModel{{Id: 1, Name: "Apple"}})
	var specs []FormTestCase

	// 1. Define Helper Types
	type FormMod func(f *form.FormDefinition[BasicModel])

	// 2. Define Helpers
	// addWithForm allows mutating the parent form (essential for Grid/Column tests)
	addWithForm := func(name string, mod FormMod, item SharedMethods, checks ...ElementCheck) {
		f := Form("name", d)
		if mod != nil {
			mod(f)
		}
		f.Schema(item)

		specs = append(specs, FormTestCase{
			Name:   fmt.Sprintf("%s - Shared %s", componentName, name),
			Form:   f,
			Checks: checks,
		})
	}

	// add is the simple version for standard component tests
	add := func(name string, item SharedMethods, checks ...ElementCheck) {
		addWithForm(name, nil, item, checks...)
	}

	// =========================================================================
	// INTERACTION (Live, Debounce)
	// =========================================================================

	if adapters.Live != nil {
		add("Live", adapters.Live(baseFactory("Name")), ElementCheck{
			Selector: selector,
			Attributes: map[string]string{
				"hx-post":    "/create/form/live",
				"hx-trigger": "input changed delay:500ms",
				"hx-swap":    "morph",
			},
		})
	}

	if adapters.LiveFn != nil {
		// True Case
		add("LiveFn (True)", adapters.LiveFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) bool { return true }), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{"hx-post": "/create/form/live"},
		})

		// False Case (Negative assertion)
		add("LiveFn (False)", adapters.LiveFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) bool { return false }), ElementCheck{
			Selector:          selector,
			MissingAttributes: collections.SetOf("hx-post", "hx-trigger", "hx-swap", "hx-ext", "hx-target"),
		})
	}

	if adapters.Debounce != nil && adapters.Live != nil {
		// Note: We are assuming Debounce attaches validation attributes.
		// If your component requires .Live() to be chained to see the trigger, verify that here.
		// For this test, we assume the component factory handles the stacking or Debounce works independently.
		c := baseFactory("Name")
		adapters.Live(c) // Chain Live if needed for the trigger to appear
		add("Debounce", adapters.Debounce(c, 750), ElementCheck{
			Selector: selector,
			Attributes: map[string]string{
				"hx-trigger": "input changed delay:750ms",
			},
		})
	}

	if adapters.DebounceFn != nil && adapters.Live != nil {
		c := baseFactory("Name")
		adapters.Live(c)
		add("DebounceFn", adapters.DebounceFn(c, func(_ *context.FieldContext[BasicModel]) uint { return 234 }), ElementCheck{
			Selector: selector,
			Attributes: map[string]string{
				"hx-trigger": "input changed delay:234ms",
			},
		})
	}

	// =========================================================================
	// ATTRIBUTES & LABELS
	// =========================================================================

	if adapters.Attributes != nil {
		add("Attributes", adapters.Attributes(baseFactory("Name"), templ.Attributes{"data-test": "active", "@click": "console.log"}), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{"data-test": "active", "@click": "console.log"},
		})
	}

	if adapters.AttributesFn != nil {
		add("AttributesFn", adapters.AttributesFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) templ.Attributes {
			return templ.Attributes{"hx-post": "random-url"}
		}), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{"hx-post": "random-url"},
		})
	}

	if adapters.Label != nil {
		add("Label", adapters.Label(baseFactory("Name"), "Static Label"), ElementCheck{
			Selector: fmt.Sprintf("label[for='Name']"),
			Text:     "Static Label",
		})
	}

	if adapters.LabelFn != nil {
		add("LabelFn", adapters.LabelFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) string {
			return "Dynamic Label"
		}), ElementCheck{
			Selector: fmt.Sprintf("label[for='Name']"),
			Text:     "Dynamic Label",
		})
	}

	// =========================================================================
	// STATE (Required, Disabled, ReadOnly)
	// =========================================================================

	if adapters.Required != nil {
		add("Required", adapters.Required(baseFactory("Name")), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{"required": ""},
		})
	}

	if adapters.Disabled != nil {
		add("Disabled", adapters.Disabled(baseFactory("Name")), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{"disabled": ""},
		})
	}

	if adapters.DisabledFn != nil {
		add("DisabledFn (True)", adapters.DisabledFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) bool { return true }), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{"disabled": ""},
		})
		add("DisabledFn (False)", adapters.DisabledFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) bool { return false }), ElementCheck{
			Selector:          selector,
			MissingAttributes: collections.SetOf("disabled"),
		})
	}

	if adapters.ReadOnly != nil {
		add("ReadOnly", adapters.ReadOnly(baseFactory("Name")), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{"readonly": ""},
		})
	}

	if adapters.ReadOnlyFn != nil {
		add("ReadOnlyFn (True)", adapters.ReadOnlyFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) bool { return true }), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{"readonly": ""},
		})
		add("ReadOnlyFn (False)", adapters.ReadOnlyFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) bool { return false }), ElementCheck{
			Selector:          selector,
			MissingAttributes: collections.SetOf("readonly"),
		})
	}

	// =========================================================================
	// DEFAULTS
	// =========================================================================

	if adapters.DefaultValue != nil {
		add("DefaultValue", adapters.DefaultValue(baseFactory("Name"), "Apple"), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{":value": "'Apple'"},
		})
	}

	if adapters.DefaultValueFn != nil {
		add("DefaultValueFn", adapters.DefaultValueFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) string { return "Apple" }), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{":value": "'Apple'"},
		})
	}

	if adapters.DefaultArrValue != nil {
		add("DefaultArrValue", adapters.DefaultArrValue(baseFactory("Name"), []string{"Apple"}), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{":value": "'Apple'"}, // Verify how your array serialization looks in HTML
		})
	}

	if adapters.DefaultArrValueFn != nil {
		add("DefaultArrValueFn", adapters.DefaultArrValueFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) []string { return []string{"Apple"} }), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{":value": "'Apple'"},
		})
	}

	// =========================================================================
	// GRID & COLUMNS (Complex Form Mutation Tests)
	// =========================================================================

	// 1. Fixed Columns
	if adapters.ColumnSpanFixed != nil {
		// Basic Fixed
		addWithForm("ColumnSpanFixed",
			func(f *form.FormDefinition[BasicModel]) { f.FixedColumns(2) },
			adapters.ColumnSpanFixed(baseFactory("Name"), 2),
			ElementCheck{
				Selector: selector,
				Classes:  []string{"col-span-2"},
				Closest:  "[data-grid-item]",
			},
		)

		// Upper Bound Check (Requested > Form Limit)
		addWithForm("ColumnSpanFixed - Upper Bounded",
			func(f *form.FormDefinition[BasicModel]) { f.FixedColumns(2) },
			adapters.ColumnSpanFixed(baseFactory("Name"), 3),
			ElementCheck{
				Selector: selector,
				Classes:  []string{"col-span-2"}, // Should clamp to 2
				Closest:  "[data-grid-item]",
			},
		)

		// Lower Bound Check (Negative)
		addWithForm("ColumnSpanFixed - Lower Bounded",
			func(f *form.FormDefinition[BasicModel]) { f.FixedColumns(2) },
			adapters.ColumnSpanFixed(baseFactory("Name"), -1),
			ElementCheck{
				Selector: selector,
				Classes:  []string{"col-span-1"}, // Should clamp to 1
				Closest:  "[data-grid-item]",
			},
		)
	}

	if adapters.ColumnSpanFixedFn != nil {
		addWithForm("ColumnSpanFixedFn",
			func(f *form.FormDefinition[BasicModel]) { f.FixedColumns(2) },
			adapters.ColumnSpanFixedFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) int { return 2 }),
			ElementCheck{
				Selector: selector,
				Classes:  []string{"col-span-2"},
				Closest:  "[data-grid-item]",
			},
		)
	}

	// 2. Dynamic Columns
	if adapters.ColumnSpan != nil {
		// Standard Dynamic
		addWithForm("ColumnSpan",
			func(f *form.FormDefinition[BasicModel]) { f.FixedColumns(10) },
			adapters.ColumnSpan(baseFactory("Name"), map[string]int{"xs": 2, "md": 5, "lg": 8}),
			ElementCheck{
				Selector: selector,
				Classes:  []string{"col-span-2", "md:col-span-5", "lg:col-span-8"},
				Closest:  "[data-grid-item]",
			},
		)
	}

	if adapters.ColumnSpanFn != nil {
		// Bounded by Form Columns (Complex)
		addWithForm("ColumnSpanFn - Bounded by Form Config",
			func(f *form.FormDefinition[BasicModel]) {
				f.Columns(map[string]int{"xs": 1, "md": 6, "lg": 7}) // Form limits
			},
			adapters.ColumnSpanFn(baseFactory("Name"), func(_ *context.FieldContext[BasicModel]) map[string]int {
				return map[string]int{"xs": 2, "md": 5, "lg": 8} // Requesting 2, 5, 8
			}),
			ElementCheck{
				Selector: selector,
				// Expecting: xs:1 (clamped from 2), md:5 (ok), lg:7 (clamped from 8)
				Classes: []string{"col-span-1", "md:col-span-5", "lg:col-span-7"},
				Closest: "[data-grid-item]",
			},
		)
	}

	// 3. Full Span
	if adapters.ColumnSpanFull != nil {
		// With Dynamic Columns
		addWithForm("ColumnSpanFull - Dynamic",
			func(f *form.FormDefinition[BasicModel]) {
				f.Columns(map[string]int{"xs": 1, "md": 6, "lg": 7})
			},
			adapters.ColumnSpanFull(baseFactory("Name")),
			ElementCheck{
				Selector: selector,
				Classes:  []string{"col-span-1", "md:col-span-6", "lg:col-span-7"},
				Closest:  "[data-grid-item]",
			},
		)

		// With Fixed Columns
		addWithForm("ColumnSpanFull - Fixed",
			func(f *form.FormDefinition[BasicModel]) { f.FixedColumns(2) },
			adapters.ColumnSpanFull(baseFactory("Name")),
			ElementCheck{
				Selector: selector,
				Classes:  []string{"col-span-2"},
				Closest:  "[data-grid-item]",
			},
		)
	}

	// =========================================================================
	// LIFECYCLE MUTATIONS
	// =========================================================================

	if adapters.MutateStateBeforeFill != nil {
		add("MutateStateBeforeFill", adapters.MutateStateBeforeFill(baseFactory("Name"), func(state []string, _ *context.FieldContext[BasicModel]) ([]string, error) {
			if len(state) == 0 {
				return []string{"Apple"}, nil
			}
			return []string{state[0] + "Apple"}, nil
		}), ElementCheck{
			Selector:   selector,
			Attributes: map[string]string{":value": "'Apple'"},
		})
	}

	return specs
}

type SharedMethods interface {
	field.IFormFieldResolvable[BasicModel]
}

func TestFormConfiguration(t *testing.T) {
	batch.RegisterUserType[BasicModel]()
	iridium.InitDefaultBootstraps()

	var tests []FormTestCase

	// --- INPUT COMPONENT TESTS ---
	tests = append(tests, GenerateSharedSpecs[*components.InputResolvable[BasicModel]](
		"Input",
		"input[name='Name']",
		func(name string) *components.InputResolvable[BasicModel] { return FormInput(name) },
		SharedSpecAdapters[*components.InputResolvable[BasicModel]]{
			Live: func(c *components.InputResolvable[BasicModel]) SharedMethods { return c.Live() },
			LiveFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.LiveFn(fn)
			},
			Debounce: func(c *components.InputResolvable[BasicModel], v uint) SharedMethods { return c.Debounce(v) },
			DebounceFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) uint) SharedMethods {
				return c.DebounceFn(fn)
			},
			Required: func(c *components.InputResolvable[BasicModel]) SharedMethods { return c.Required() },
			Label:    func(c *components.InputResolvable[BasicModel], v string) SharedMethods { return c.Label(v) },
			LabelFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.LabelFn(fn)
			},
			DefaultValue: func(c *components.InputResolvable[BasicModel], v string) SharedMethods { return c.DefaultValue(v) },
			DefaultValueFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.DefaultValueFn(fn)
			},
			DefaultArrValue: func(c *components.InputResolvable[BasicModel], v []string) SharedMethods { return c.DefaultArrValue(v) },
			DefaultArrValueFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) []string) SharedMethods {
				return c.DefaultArrValueFn(fn)
			},
			Disabled: func(c *components.InputResolvable[BasicModel]) SharedMethods { return c.Disabled() },
			DisabledFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.DisabledFn(fn)
			},
			ReadOnly: func(c *components.InputResolvable[BasicModel]) SharedMethods { return c.ReadOnly() },
			ReadOnlyFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.ReadOnlyFn(fn)
			},
			ColumnSpanFixed: func(c *components.InputResolvable[BasicModel], v int) SharedMethods { return c.ColumnSpanFixed(v) },
			ColumnSpanFixedFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) int) SharedMethods {
				return c.ColumnSpanFixedFn(fn)
			},
			ColumnSpan: func(c *components.InputResolvable[BasicModel], m map[string]int) SharedMethods {
				return c.ColumnSpan(m)
			},
			ColumnSpanFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) map[string]int) SharedMethods {
				return c.ColumnSpanFn(fn)
			},
			ColumnSpanFull: func(c *components.InputResolvable[BasicModel]) SharedMethods { return c.ColumnSpanFull() },
			Attributes: func(c *components.InputResolvable[BasicModel], v templ.Attributes) SharedMethods {
				return c.Attributes(v)
			},
			AttributesFn: func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) templ.Attributes) SharedMethods {
				return c.AttributesFn(fn)
			},
			MutateStateBeforeFill: func(c *components.InputResolvable[BasicModel], fn func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error)) SharedMethods {
				return c.MutateStateBeforeFill(fn)
			},
		},
	)...)
	tests = append(tests, GenerateSharedSpecs[*components.RadioResolvable[BasicModel]](
		"Radio",
		"input[type='radio'][name='Name']", // Targets the radio inputs
		func(name string) *components.RadioResolvable[BasicModel] { return FormRadio(name) },
		SharedSpecAdapters[*components.RadioResolvable[BasicModel]]{
			Live: func(c *components.RadioResolvable[BasicModel]) SharedMethods { return c.Live() },
			LiveFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.LiveFn(fn)
			},
			Debounce: func(c *components.RadioResolvable[BasicModel], v uint) SharedMethods { return c.Debounce(v) },
			DebounceFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) uint) SharedMethods {
				return c.DebounceFn(fn)
			},
			Required: func(c *components.RadioResolvable[BasicModel]) SharedMethods { return c.Required() },
			Label:    func(c *components.RadioResolvable[BasicModel], v string) SharedMethods { return c.Label(v) },
			LabelFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.LabelFn(fn)
			},
			DefaultValue: func(c *components.RadioResolvable[BasicModel], v string) SharedMethods { return c.DefaultValue(v) },
			DefaultValueFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.DefaultValueFn(fn)
			},
			DefaultArrValue: func(c *components.RadioResolvable[BasicModel], v []string) SharedMethods { return c.DefaultArrValue(v) },
			DefaultArrValueFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) []string) SharedMethods {
				return c.DefaultArrValueFn(fn)
			},
			Disabled: func(c *components.RadioResolvable[BasicModel]) SharedMethods { return c.Disabled() },
			DisabledFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.DisabledFn(fn)
			},
			ReadOnly: func(c *components.RadioResolvable[BasicModel]) SharedMethods { return c.ReadOnly() },
			ReadOnlyFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.ReadOnlyFn(fn)
			},
			ColumnSpanFixed: func(c *components.RadioResolvable[BasicModel], v int) SharedMethods { return c.ColumnSpanFixed(v) },
			ColumnSpanFixedFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) int) SharedMethods {
				return c.ColumnSpanFixedFn(fn)
			},
			ColumnSpan: func(c *components.RadioResolvable[BasicModel], m map[string]int) SharedMethods {
				return c.ColumnSpan(m)
			},
			ColumnSpanFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) map[string]int) SharedMethods {
				return c.ColumnSpanFn(fn)
			},
			ColumnSpanFull: func(c *components.RadioResolvable[BasicModel]) SharedMethods { return c.ColumnSpanFull() },
			Attributes: func(c *components.RadioResolvable[BasicModel], v templ.Attributes) SharedMethods {
				return c.Attributes(v)
			},
			AttributesFn: func(c *components.RadioResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) templ.Attributes) SharedMethods {
				return c.AttributesFn(fn)
			},
			MutateStateBeforeFill: func(c *components.RadioResolvable[BasicModel], fn func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error)) SharedMethods {
				return c.MutateStateBeforeFill(fn)
			},
		},
	)...)
	tests = append(tests, GenerateSharedSpecs[*components.TextAreaResolvable[BasicModel]](
		"TextArea",
		"textarea[name='Name']", // Targets the <textarea>
		func(name string) *components.TextAreaResolvable[BasicModel] { return FormTextArea(name) },
		SharedSpecAdapters[*components.TextAreaResolvable[BasicModel]]{
			Live: func(c *components.TextAreaResolvable[BasicModel]) SharedMethods { return c.Live() },
			LiveFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.LiveFn(fn)
			},
			Debounce: func(c *components.TextAreaResolvable[BasicModel], v uint) SharedMethods { return c.Debounce(v) },
			DebounceFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) uint) SharedMethods {
				return c.DebounceFn(fn)
			},
			Required: func(c *components.TextAreaResolvable[BasicModel]) SharedMethods { return c.Required() },
			Label:    func(c *components.TextAreaResolvable[BasicModel], v string) SharedMethods { return c.Label(v) },
			LabelFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.LabelFn(fn)
			},
			DefaultValue: func(c *components.TextAreaResolvable[BasicModel], v string) SharedMethods { return c.DefaultValue(v) },
			DefaultValueFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.DefaultValueFn(fn)
			},
			DefaultArrValue: func(c *components.TextAreaResolvable[BasicModel], v []string) SharedMethods {
				return c.DefaultArrValue(v)
			},
			DefaultArrValueFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) []string) SharedMethods {
				return c.DefaultArrValueFn(fn)
			},
			Disabled: func(c *components.TextAreaResolvable[BasicModel]) SharedMethods { return c.Disabled() },
			DisabledFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.DisabledFn(fn)
			},
			ReadOnly: func(c *components.TextAreaResolvable[BasicModel]) SharedMethods { return c.ReadOnly() },
			ReadOnlyFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.ReadOnlyFn(fn)
			},
			ColumnSpanFixed: func(c *components.TextAreaResolvable[BasicModel], v int) SharedMethods { return c.ColumnSpanFixed(v) },
			ColumnSpanFixedFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) int) SharedMethods {
				return c.ColumnSpanFixedFn(fn)
			},
			ColumnSpan: func(c *components.TextAreaResolvable[BasicModel], m map[string]int) SharedMethods {
				return c.ColumnSpan(m)
			},
			ColumnSpanFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) map[string]int) SharedMethods {
				return c.ColumnSpanFn(fn)
			},
			ColumnSpanFull: func(c *components.TextAreaResolvable[BasicModel]) SharedMethods { return c.ColumnSpanFull() },
			Attributes: func(c *components.TextAreaResolvable[BasicModel], v templ.Attributes) SharedMethods {
				return c.Attributes(v)
			},
			AttributesFn: func(c *components.TextAreaResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) templ.Attributes) SharedMethods {
				return c.AttributesFn(fn)
			},
			MutateStateBeforeFill: func(c *components.TextAreaResolvable[BasicModel], fn func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error)) SharedMethods {
				return c.MutateStateBeforeFill(fn)
			},
		},
	)...)
	tests = append(tests, GenerateSharedSpecs[*components.SwitchResolvable[BasicModel]](
		"Switch",
		"[name='Name']", // Targets whatever input or button holds the Name attribute
		func(name string) *components.SwitchResolvable[BasicModel] { return FormSwitch(name) },
		SharedSpecAdapters[*components.SwitchResolvable[BasicModel]]{
			Live: func(c *components.SwitchResolvable[BasicModel]) SharedMethods { return c.Live() },
			LiveFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.LiveFn(fn)
			},
			Debounce: func(c *components.SwitchResolvable[BasicModel], v uint) SharedMethods { return c.Debounce(v) },
			DebounceFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) uint) SharedMethods {
				return c.DebounceFn(fn)
			},
			Required: func(c *components.SwitchResolvable[BasicModel]) SharedMethods { return c.Required() },
			Label:    func(c *components.SwitchResolvable[BasicModel], v string) SharedMethods { return c.Label(v) },
			LabelFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.LabelFn(fn)
			},
			DefaultValue: func(c *components.SwitchResolvable[BasicModel], v string) SharedMethods { return c.DefaultValue(v) },
			DefaultValueFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.DefaultValueFn(fn)
			},
			DefaultArrValue: func(c *components.SwitchResolvable[BasicModel], v []string) SharedMethods {
				return c.DefaultArrValue(v)
			},
			DefaultArrValueFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) []string) SharedMethods {
				return c.DefaultArrValueFn(fn)
			},
			Disabled: func(c *components.SwitchResolvable[BasicModel]) SharedMethods { return c.Disabled() },
			DisabledFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.DisabledFn(fn)
			},
			ReadOnly: func(c *components.SwitchResolvable[BasicModel]) SharedMethods { return c.ReadOnly() },
			ReadOnlyFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.ReadOnlyFn(fn)
			},
			ColumnSpanFixed: func(c *components.SwitchResolvable[BasicModel], v int) SharedMethods { return c.ColumnSpanFixed(v) },
			ColumnSpanFixedFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) int) SharedMethods {
				return c.ColumnSpanFixedFn(fn)
			},
			ColumnSpan: func(c *components.SwitchResolvable[BasicModel], m map[string]int) SharedMethods {
				return c.ColumnSpan(m)
			},
			ColumnSpanFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) map[string]int) SharedMethods {
				return c.ColumnSpanFn(fn)
			},
			ColumnSpanFull: func(c *components.SwitchResolvable[BasicModel]) SharedMethods { return c.ColumnSpanFull() },
			Attributes: func(c *components.SwitchResolvable[BasicModel], v templ.Attributes) SharedMethods {
				return c.Attributes(v)
			},
			AttributesFn: func(c *components.SwitchResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) templ.Attributes) SharedMethods {
				return c.AttributesFn(fn)
			},
			MutateStateBeforeFill: func(c *components.SwitchResolvable[BasicModel], fn func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error)) SharedMethods {
				return c.MutateStateBeforeFill(fn)
			},
		},
	)...)
	tests = append(tests, GenerateSharedSpecs[*components.RangeResolvable[BasicModel]](
		"Range",
		"input[type='range']",
		func(name string) *components.RangeResolvable[BasicModel] { return FormRange(name) },
		SharedSpecAdapters[*components.RangeResolvable[BasicModel]]{
			Live: func(c *components.RangeResolvable[BasicModel]) SharedMethods { return c.Live() },
			LiveFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.LiveFn(fn)
			},
			Debounce: func(c *components.RangeResolvable[BasicModel], v uint) SharedMethods { return c.Debounce(v) },
			DebounceFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) uint) SharedMethods {
				return c.DebounceFn(fn)
			},
			Required: func(c *components.RangeResolvable[BasicModel]) SharedMethods { return c.Required() },
			Label:    func(c *components.RangeResolvable[BasicModel], v string) SharedMethods { return c.Label(v) },
			LabelFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.LabelFn(fn)
			},
			DefaultValue: func(c *components.RangeResolvable[BasicModel], v string) SharedMethods { return c.DefaultValue(v) },
			DefaultValueFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) string) SharedMethods {
				return c.DefaultValueFn(fn)
			},
			DefaultArrValue: func(c *components.RangeResolvable[BasicModel], v []string) SharedMethods { return c.DefaultArrValue(v) },
			DefaultArrValueFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) []string) SharedMethods {
				return c.DefaultArrValueFn(fn)
			},
			Disabled: func(c *components.RangeResolvable[BasicModel]) SharedMethods { return c.Disabled() },
			DisabledFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.DisabledFn(fn)
			},
			ReadOnly: func(c *components.RangeResolvable[BasicModel]) SharedMethods { return c.ReadOnly() },
			ReadOnlyFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
				return c.ReadOnlyFn(fn)
			},
			ColumnSpanFixed: func(c *components.RangeResolvable[BasicModel], v int) SharedMethods { return c.ColumnSpanFixed(v) },
			ColumnSpanFixedFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) int) SharedMethods {
				return c.ColumnSpanFixedFn(fn)
			},
			ColumnSpan: func(c *components.RangeResolvable[BasicModel], m map[string]int) SharedMethods {
				return c.ColumnSpan(m)
			},
			ColumnSpanFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) map[string]int) SharedMethods {
				return c.ColumnSpanFn(fn)
			},
			ColumnSpanFull: func(c *components.RangeResolvable[BasicModel]) SharedMethods { return c.ColumnSpanFull() },
			Attributes: func(c *components.RangeResolvable[BasicModel], v templ.Attributes) SharedMethods {
				return c.Attributes(v)
			},
			AttributesFn: func(c *components.RangeResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) templ.Attributes) SharedMethods {
				return c.AttributesFn(fn)
			},
			MutateStateBeforeFill: func(c *components.RangeResolvable[BasicModel], fn func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error)) SharedMethods {
				return c.MutateStateBeforeFill(fn)
			},
		},
	)...)

	// Run Tests
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			mux := http.NewServeMux()
			registerNewForm(mux, tt.Form)

			req := httptest.NewRequest(http.MethodGet, "/create/form", nil)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("Expected 200 OK, got %d", w.Code)
			}
			verifyHTML(t, w.Body.String(), tt.Checks)
		})
	}
}

//
//func TestFormConfiguration(t *testing.T) {
//	// Setup Iridium basics
//	batch.RegisterUserType[BasicModel]()
//	iridium.InitDefaultBootstraps()
//
//	d := arraydriver.NewArrayDriver[BasicModel]([]BasicModel{
//		{Id: 1, Name: "Apple"},
//	})
//
//	tests := []struct {
//		name   string
//		form   *form.FormDefinition[BasicModel]
//		checks []ElementCheck
//	}{
//		{
//			name: "Standard Input Render",
//			form: Form("name", d).Schema(
//				FormInput("Input"),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":   "Name",
//						"type": "text",
//						"name": "Name",
//					},
//				},
//			},
//		},
//
//		// Live
//		{
//			name: "Live",
//			form: Form("name", d).Schema(
//				FormInput("Name").Live(),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":         "Name",
//						"type":       "text",
//						"hx-post":    "/create/form/live",
//						"hx-trigger": "input changed delay:500ms",
//						"hx-swap":    "morph",
//						"hx-ext":     "alpine-morph",
//						"hx-target":  "form",
//					},
//				},
//			},
//		},
//		{
//			name: "LiveFn True",
//			form: Form("name", d).Schema(
//				FormInput("Name").LiveFn(func(ctx *context.FieldContext[BasicModel]) bool {
//					return true
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":         "Name",
//						"type":       "text",
//						"hx-post":    "/create/form/live",
//						"hx-trigger": "input changed delay:500ms",
//						"hx-swap":    "morph",
//						"hx-ext":     "alpine-morph",
//						"hx-target":  "form",
//					},
//				},
//			},
//		},
//		{
//			name: "LiveFn False",
//			form: Form("name", d).Schema(
//				FormInput("Name").LiveFn(func(ctx *context.FieldContext[BasicModel]) bool {
//					return false
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":   "Name",
//						"type": "text",
//					},
//					MissingAttributes: collections.SetOf[string]("hx-post", "hx-trigger", "hx-swap", "hx-ext", "hx-target"),
//				},
//			},
//		},
//
//		// Attributes
//		{
//			name: "Adding attributes to the input",
//			form: Form("name", d).Schema(
//				FormInput("Name").Attributes(templ.Attributes{
//					"hello":  "world",
//					"@click": "console.log('clicked')",
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":     "Name",
//						"type":   "text",
//						"hello":  "world",
//						"@click": "console.log('clicked')",
//					},
//				},
//			},
//		},
//		{
//			name: "User attributes override built-in attributes",
//			form: Form("name", d).Schema(
//				FormInput("Name").Live().Attributes(templ.Attributes{
//					"hx-post": "random-url",
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":      "Name",
//						"hx-post": "random-url",
//					},
//				},
//			},
//		},
//		{
//			name: "AttributeFn",
//			form: Form("name", d).Schema(
//				FormInput("Name").AttributesFn(func(ctx *context.FieldContext[BasicModel]) templ.Attributes {
//					return templ.Attributes{"hx-post": "random-url"}
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":      "Name",
//						"hx-post": "random-url",
//					},
//				},
//			},
//		},
//
//		// Debounce
//		{
//			name: "Debounce",
//			form: Form("name", d).Schema(
//				FormInput("Name").Debounce(750).Live(),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":         "Name",
//						"hx-trigger": "input changed delay:750ms",
//					},
//				},
//			},
//		},
//		{
//			name: "DebounceFn",
//			form: Form("name", d).Schema(
//				FormInput("Name").DebounceFn(func(ctx *context.FieldContext[BasicModel]) uint {
//					return 234
//				}).Live(),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":         "Name",
//						"hx-trigger": "input changed delay:234ms",
//					},
//				},
//			},
//		},
//
//		// Required
//		{
//			name: "Required",
//			form: Form("name", d).Schema(
//				FormInput("Name").Required(),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":       "Name",
//						"required": "",
//					},
//				},
//			},
//		},
//
//		// Label
//		{
//			name: "Label",
//			form: Form("name", d).Schema(
//				FormInput("Name").Label("Name"),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "label[for='Name']",
//					Text:     "Name",
//				},
//			},
//		},
//		{
//			name: "LabelFn",
//			form: Form("name", d).Schema(
//				FormInput("Name").LabelFn(func(ctx *context.FieldContext[BasicModel]) string {
//					return "What is good!"
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "label[for='Name']",
//					Text:     "What is good!",
//				},
//			},
//		},
//
//		// Default Value
//		{
//			name: "DefaultValue",
//			form: Form("name", d).Schema(
//				FormInput("Name").DefaultValue("Apple"),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":     "Name",
//						"type":   "text",
//						":value": "'Apple'",
//					},
//				},
//			},
//		},
//		{
//			name: "DefaultValueFn",
//			form: Form("name", d).Schema(
//				FormInput("Name").DefaultValueFn(func(ctx *context.FieldContext[BasicModel]) string {
//					return "Apple"
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":     "Name",
//						"type":   "text",
//						":value": "'Apple'",
//					},
//				},
//			},
//		},
//
//		// Default Value Arr
//		{
//			name: "DefaultArrValue",
//			form: Form("name", d).Schema(
//				FormInput("Name").DefaultArrValue([]string{"Apple"}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":     "Name",
//						"type":   "text",
//						":value": "'Apple'",
//					},
//				},
//			},
//		},
//		{
//			name: "DefaultArrValueFn",
//			form: Form("name", d).Schema(
//				FormInput("Name").DefaultArrValueFn(func(ctx *context.FieldContext[BasicModel]) []string {
//					return []string{"Apple"}
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":     "Name",
//						"type":   "text",
//						":value": "'Apple'",
//					},
//				},
//			},
//		},
//
//		// Disabled
//		{
//			name: "Disabled",
//			form: Form("name", d).Schema(
//				FormInput("Name").Disabled(),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":       "Name",
//						"disabled": "",
//					},
//				},
//			},
//		},
//		{
//			name: "DisabledFn True",
//			form: Form("name", d).Schema(
//				FormInput("Name").DisabledFn(func(ctx *context.FieldContext[BasicModel]) bool {
//					return true
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":       "Name",
//						"disabled": "",
//					},
//				},
//			},
//		},
//		{
//			name: "DisabledFn False",
//			form: Form("name", d).Schema(
//				FormInput("Name").DisabledFn(func(ctx *context.FieldContext[BasicModel]) bool {
//					return false
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id": "Name",
//					},
//					MissingAttributes: collections.SetOf[string]("disabled"),
//				},
//			},
//		},
//
//		// Readonly
//		{
//			name: "Readonly",
//			form: Form("name", d).Schema(
//				FormInput("Name").ReadOnly(),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":       "Name",
//						"readonly": "",
//					},
//				},
//			},
//		},
//		{
//			name: "ReadonlyFn True",
//			form: Form("name", d).Schema(
//				FormInput("Name").ReadOnlyFn(func(ctx *context.FieldContext[BasicModel]) bool {
//					return true
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":       "Name",
//						"readonly": "",
//					},
//				},
//			},
//		},
//		{
//			name: "ReadonlyFn False",
//			form: Form("name", d).Schema(
//				FormInput("Name").ReadOnlyFn(func(ctx *context.FieldContext[BasicModel]) bool {
//					return false
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id": "Name",
//					},
//					MissingAttributes: collections.SetOf[string]("readonly"),
//				},
//			},
//		},
//
//		// Column Span Fixed
//		{
//			name: "ColumnSpanFixed",
//			form: Form("name", d).FixedColumns(2).Schema(
//				FormInput("Name").ColumnSpanFixed(2),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-2"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//		{
//			name: "ColumnSpanFixedFn",
//			form: Form("name", d).FixedColumns(2).Schema(
//				FormInput("Name").ColumnSpanFixedFn(func(ctx *context.FieldContext[BasicModel]) int {
//					return 2
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-2"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//		{
//			name: "ColumnSpanFixed Is Upper Bounded by Form Columns",
//			form: Form("name", d).FixedColumns(2).Schema(
//				FormInput("Name").ColumnSpanFixed(3),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-2"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//		{
//			name: "ColumnSpanFixed Is Lower Bounded by Form Columns",
//			form: Form("name", d).FixedColumns(2).Schema(
//				FormInput("Name").ColumnSpanFixed(-1),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-1"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//
//		// Column Span Dynamic
//		{
//			name: "ColumnSpan",
//			form: Form("name", d).FixedColumns(10).Schema(
//				FormInput("Name").ColumnSpan(map[string]int{
//					"xs": 2,
//					"md": 5,
//					"lg": 8,
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-2", "md:col-span-5", "lg:col-span-8"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//		{
//			name: "ColumnSpanFn",
//			form: Form("name", d).FixedColumns(10).Schema(
//				FormInput("Name").ColumnSpanFn(func(ctx *context.FieldContext[BasicModel]) map[string]int {
//					return map[string]int{
//						"xs": 2,
//						"md": 5,
//						"lg": 8,
//					}
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-2", "md:col-span-5", "lg:col-span-8"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//		{
//			name: "ColumnSpan Bounded by form columns",
//			form: Form("name", d).Columns(map[string]int{
//				"xs": 1,
//				"md": 6,
//				"lg": 7,
//			}).Schema(
//				FormInput("Name").ColumnSpanFn(func(ctx *context.FieldContext[BasicModel]) map[string]int {
//					return map[string]int{
//						"xs": 2,
//						"md": 5,
//						"lg": 8,
//					}
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-1", "md:col-span-5", "lg:col-span-7"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//
//		// Column Span Full
//		{
//			name: "ColumnSpanFull with dynamic columns",
//			form: Form("name", d).Columns(map[string]int{
//				"xs": 1,
//				"md": 6,
//				"lg": 7,
//			}).Schema(
//				FormInput("Name").ColumnSpanFull(),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-1", "md:col-span-6", "lg:col-span-7"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//		{
//			name: "ColumnSpanFull with fixed columns",
//			form: Form("name", d).FixedColumns(2).Schema(
//				FormInput("Name").ColumnSpanFull(),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Classes:  []string{"col-span-2"},
//					Closest:  "[data-grid-item]",
//				},
//			},
//		},
//
//		// Mutate State Before Fill
//		{
//			name: "Mutate State Before Fill",
//			form: Form("name", d).Schema(
//				FormInput("Name").MutateStateBeforeFill(func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error) {
//					if len(state) == 0 {
//						return []string{"Apple"}, nil
//					}
//					return []string{state[0] + "Apple"}, nil
//				}),
//			),
//			checks: []ElementCheck{
//				{
//					Selector: "input[name='Name']",
//					Attributes: map[string]string{
//						"id":     "Name",
//						"type":   "text",
//						":value": "'Apple'",
//					},
//				},
//			},
//		},
//	}
//
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			// 1. Render logic
//			mux := http.NewServeMux()
//			registerNewForm(mux, tt.form)
//
//			req := httptest.NewRequest(http.MethodGet, "/create/form", nil)
//			w := httptest.NewRecorder()
//			mux.ServeHTTP(w, req)
//
//			if w.Code != http.StatusOK {
//				t.Fatalf("Expected 200 OK, got %d", w.Code)
//			}
//
//			// 2. Assertions
//			verifyHTML(t, w.Body.String(), tt.checks)
//		})
//	}
//}

func verifyHTML(t *testing.T, htmlBody string, checks []ElementCheck) {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		t.Fatalf("Failed to parse HTML: %v", err)
	}

	for _, check := range checks {
		selection := doc.Find(check.Selector)

		// 1. Check Existence
		if selection.Length() == 0 {
			t.Errorf("FAIL: Selector %q not found in HTML", check.Selector)
			continue
		}

		if check.Closest != "" {
			parent := selection.Closest(check.Closest)
			if parent.Length() == 0 {
				t.Errorf("[%s] Could not find ancestor matching %q", check.Selector, check.Closest)
				continue
			}
			selection = parent
		}

		// 2. Check Attributes (Exact Match)
		for key, expectedVal := range check.Attributes {
			// Check attributes are present
			actualVal, exists := selection.Attr(key)
			if !exists {
				t.Errorf("[%s] Missing attribute: %s", check.Selector, key)
			} else if actualVal != expectedVal {
				t.Errorf("[%s] Attribute %s mismatch.\nExpected: %q\nGot:      %q",
					check.Selector, key, expectedVal, actualVal)
			}
		}

		// Check certain attributes aren't present
		for _, missingAttr := range check.MissingAttributes.ToSlice() {
			_, exists := selection.Attr(missingAttr)
			if exists {
				t.Errorf("[%s] Unexpected attribute: %s", check.Selector, missingAttr)
			}
		}

		// 3. Check Classes (Contains)
		if len(check.Classes) > 0 {
			classStr, _ := selection.Attr("class")
			classes := strings.Fields(classStr)
			for _, reqClass := range check.Classes {
				found := false
				for _, c := range classes {
					if c == reqClass {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("[%s] Missing expected class: %q. (Found: %s)",
						check.Selector, reqClass, classStr)
				}
			}
		}

		// 4. Check Text
		if check.Text != "" {
			actualText := strings.TrimSpace(selection.Text())
			if actualText != check.Text {
				t.Errorf("[%s] Text mismatch. Expected %q, got %q",
					check.Selector, check.Text, actualText)
			}
		}
	}
}
