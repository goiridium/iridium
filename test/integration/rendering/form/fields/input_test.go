package fields_test

import (
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
)

func TestRenderTextInput(t *testing.T) {
	setup()
	d := getDriver()
	selector := "input[name='Name']"

	tests := []FormTestCase{

		// /
		// / Common Tests
		// /
		{
			Name: "Standard RenderInputTests Render",
			Form: Form("name", d).Schema(
				FormInput("Name"),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":   "Name",
						"type": "text",
						"name": "Name",
					},
				},
			},
		},
		{
			Name: "Pattern renders the browser validation attribute",
			Form: Form("name", d).Schema(
				FormInput("Name").Pattern(`^[A-Za-z-]+$`),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"pattern": "^[A-Za-z-]+$",
					},
				},
			},
		},
		{
			Name: "Clearable renders a value-aware control",
			Form: Form("name", d).Schema(
				FormInput("Name").Clearable().DefaultValue("Apple"),
			),
			Checks: []ElementCheck{
				{
					Selector: ".ir-input-wrapper",
					Attributes: map[string]string{
						"x-data": "global_input",
					},
				},
				{
					Selector: ".ir-input-clear",
					Attributes: map[string]string{
						"type":             "button",
						"data-input-clear": "",
						"x-show":           "hasValue",
						// A live update can add the control to a wrapper set
						// up without it, holding a value already.
						"x-init": "syncValue()",
					},
				},
				{
					Selector: selector,
					Attributes: map[string]string{
						"data-icon-right": "",
					},
				},
			},
		},
		{
			Name: "Clearable does not override disabled state",
			Form: Form("name", d).Schema(
				FormInput("Name").Clearable().Disabled(),
			),
			Checks: []ElementCheck{
				{
					Selector: ".ir-input-clear",
					Missing:  true,
				},
			},
		},
		{
			Name: "Clearable does not override read-only state",
			Form: Form("name", d).Schema(
				FormInput("Name").Clearable().ReadOnly(),
			),
			Checks: []ElementCheck{
				{
					Selector: ".ir-input-clear",
					Missing:  true,
				},
			},
		},
		// The wrapper was x-data="{ show: false }" without the clear control,
		// so a live update that enabled a clearable input morphed the kept
		// wrapper to global_input, which Alpine never set up: "hasValue" was
		// undefined. The wrapper is the same component either way.
		{
			Name: "A disabled clearable input has the same wrapper component",
			Form: Form("name", d).Schema(
				FormInput("Name").Clearable().Disabled(),
			),
			Checks: []ElementCheck{
				{
					Selector:   ".ir-input-wrapper",
					Attributes: map[string]string{"x-data": "global_input"},
				},
			},
		},
		{
			Name: "A plain input has the same wrapper component",
			Form: Form("name", d).Schema(
				FormInput("Name"),
			),
			Checks: []ElementCheck{
				{
					Selector:   ".ir-input-wrapper",
					Attributes: map[string]string{"x-data": "global_input"},
				},
			},
		},
		{
			Name: "Password uses browser credential semantics",
			Form: Form("name", d).Schema(
				FormInput("Name").Password(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"x-bind:type":     "show ? 'text' : \"password\"",
						"autocomplete":    "off",
						"data-icon-right": "",
					},
				},
				{
					Selector: ".ir-input-password-visibility",
					Attributes: map[string]string{
						"aria-controls": "Name",
					},
				},
			},
		},
		{
			Name: "VisualPassword masks a text input without credential semantics",
			Form: Form("name", d).Schema(
				FormInput("Name").VisualPassword(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"type":                 "text",
						"autocomplete":         "off",
						"data-obscured":        "",
						"x-bind:data-revealed": "show ? '' : null",
						"data-icon-right":      "",
						"spellcheck":           "false",
						"autocorrect":          "off",
						"autocapitalize":       "none",
					},
					MissingAttributes: collections.SetOf[string]("x-bind:type"),
				},
				{
					Selector: ".ir-input-password-visibility",
					Attributes: map[string]string{
						"aria-controls": "Name",
					},
				},
			},
		},

		// Live
		{
			Name: "Live",
			Form: Form("name", d).Schema(
				FormInput("Name").Live(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":                       "Name",
						"type":                     "text",
						"hx-post":                  "/create/form/live",
						"hx-trigger":               "input changed delay:500ms",
						"hx-swap":                  "outerMorph",
						"data-iridium-live-field":  "Name",
						"data-iridium-live-policy": "replace",
						"hx-target":                "closest form",
					},
				},
			},
		},
		// LiveOnBlur sends the change when the user leaves the field, not
		// while they type, so its trigger is the input's change event.
		{
			Name: "LiveOnBlur",
			Form: Form("name", d).Schema(
				FormInput("Name").LiveOnBlur(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":                       "Name",
						"type":                     "text",
						"hx-post":                  "/create/form/live",
						"hx-trigger":               "change",
						"hx-swap":                  "outerMorph",
						"data-iridium-live-field":  "Name",
						"data-iridium-live-policy": "replace",
						"hx-target":                "closest form",
					},
				},
			},
		},
		{
			Name: "LiveFn True",
			Form: Form("name", d).Schema(
				FormInput("Name").LiveFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return true, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":                       "Name",
						"type":                     "text",
						"hx-post":                  "/create/form/live",
						"hx-trigger":               "input changed delay:500ms",
						"hx-swap":                  "outerMorph",
						"data-iridium-live-field":  "Name",
						"data-iridium-live-policy": "replace",
						"hx-target":                "closest form",
					},
				},
			},
		},
		{
			Name: "LiveFn False",
			Form: Form("name", d).Schema(
				FormInput("Name").LiveFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return false, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":   "Name",
						"type": "text",
					},
					MissingAttributes: collections.SetOf[string]("data-iridium-live-field", "data-iridium-live-policy", "hx-post", "hx-sync", "hx-trigger", "hx-swap", "hx-target"),
				},
			},
		},

		// Attributes
		{
			Name: "Adding attributes to the input",
			Form: Form("name", d).Schema(
				FormInput("Name").Attributes(templ.Attributes{
					"hello":  "world",
					"@click": "console.log('clicked')",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":     "Name",
						"type":   "text",
						"hello":  "world",
						"@click": "console.log('clicked')",
					},
				},
			},
		},
		{
			Name: "User attributes override built-in attributes",
			Form: Form("name", d).Schema(
				FormInput("Name").Live().Attributes(templ.Attributes{
					"hx-post": "random-url",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":      "Name",
						"hx-post": "random-url",
					},
				},
			},
		},
		{
			Name: "AttributeFn",
			Form: Form("name", d).Schema(
				FormInput("Name").AttributesFn(func(ctx *ctxform.Field[BasicModel]) (templ.Attributes, error) {
					return templ.Attributes{"hx-post": "random-url"}, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":      "Name",
						"hx-post": "random-url",
					},
				},
			},
		},

		// Debounce
		{
			Name: "Debounce",
			Form: Form("name", d).Schema(
				FormInput("Name").Debounce(750 * time.Millisecond).Live(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":         "Name",
						"hx-trigger": "input changed delay:750ms",
					},
				},
			},
		},
		{
			Name: "DebounceFn",
			Form: Form("name", d).Schema(
				FormInput("Name").DebounceFn(func(ctx *ctxform.Field[BasicModel]) (time.Duration, error) {
					return 234 * time.Millisecond, nil
				}).Live(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":         "Name",
						"hx-trigger": "input changed delay:234ms",
					},
				},
			},
		},

		// Required
		{
			Name: "Required",
			Form: Form("name", d).Schema(
				FormInput("Name").Required(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":       "Name",
						"required": "",
					},
				},
			},
		},
		{
			Name: "HideRequired keeps validation and hides indicator",
			Form: Form("name", d).Schema(
				FormInput("Name").Required().HideRequired(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":       "Name",
						"required": "",
					},
				},
				{
					Selector: ".ir-required-icon",
					Missing:  true,
				},
			},
		},

		// Label
		{
			Name: "Label",
			Form: Form("name", d).Schema(
				FormInput("Name").Label("Name"),
			),
			Checks: []ElementCheck{
				{
					Selector: "label[for='Name']",
					Text:     "Name",
				},
			},
		},
		{
			Name: "LabelFn",
			Form: Form("name", d).Schema(
				FormInput("Name").LabelFn(func(ctx *ctxform.Field[BasicModel]) (string, error) {
					return "What is good!", nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "label[for='Name']",
					Text:     "What is good!",
				},
			},
		},

		// Default Value
		{
			Name: "DefaultValue",
			Form: Form("name", d).Schema(
				FormInput("Name").DefaultValue("Apple"),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":    "Name",
						"type":  "text",
						"value": "Apple",
					},
				},
			},
		},
		{
			Name: "DefaultValueFn",
			Form: Form("name", d).Schema(
				FormInput("Name").DefaultValueFn(func(ctx *ctxform.Field[BasicModel]) (string, error) {
					return "Apple", nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":    "Name",
						"type":  "text",
						"value": "Apple",
					},
				},
			},
		},

		// Default Value Arr
		{
			Name: "DefaultValueArr",
			Form: Form("name", d).Schema(
				FormInput("Name").DefaultValue("Apple"),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":    "Name",
						"type":  "text",
						"value": "Apple",
					},
				},
			},
		},
		{
			Name: "DefaultValueArrFn",
			Form: Form("name", d).Schema(
				FormInput("Name").DefaultValueFn(func(ctx *ctxform.Field[BasicModel]) (string, error) {
					return "Apple", nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":    "Name",
						"type":  "text",
						"value": "Apple",
					},
				},
			},
		},

		// Disabled
		{
			Name: "Disabled",
			Form: Form("name", d).Schema(
				FormInput("Name").Disabled(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":       "Name",
						"disabled": "",
					},
				},
			},
		},
		{
			Name: "DisabledFn True",
			Form: Form("name", d).Schema(
				FormInput("Name").DisabledFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return true, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":       "Name",
						"disabled": "",
					},
				},
			},
		},
		{
			Name: "DisabledFn False",
			Form: Form("name", d).Schema(
				FormInput("Name").DisabledFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return false, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
					MissingAttributes: collections.SetOf[string]("disabled"),
				},
			},
		},

		// Readonly
		{
			Name: "Readonly",
			Form: Form("name", d).Schema(
				FormInput("Name").ReadOnly(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":       "Name",
						"readonly": "",
					},
				},
			},
		},
		{
			Name: "ReadonlyFn True",
			Form: Form("name", d).Schema(
				FormInput("Name").ReadOnlyFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return true, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":       "Name",
						"readonly": "",
					},
				},
			},
		},
		{
			Name: "ReadonlyFn False",
			Form: Form("name", d).Schema(
				FormInput("Name").ReadOnlyFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return false, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
					MissingAttributes: collections.SetOf[string]("readonly"),
				},
			},
		},

		// Column Span Fixed
		{
			Name: "ColumnSpanFixed",
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
				FormInput("Name").ColumnSpanFixed(2),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-2"},
					Closest:  "[data-grid-item]",
				},
			},
		},
		{
			Name: "ColumnSpanFixedFn",
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
				FormInput("Name").ColumnSpanFixedFn(func(ctx *ctxform.Field[BasicModel]) (int, error) {
					return 2, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-2"},
					Closest:  "[data-grid-item]",
				},
			},
		},
		{
			Name: "ColumnSpanFixed Is Upper Bounded by Form Columns",
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
				FormInput("Name").ColumnSpanFixed(3),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-2"},
					Closest:  "[data-grid-item]",
				},
			},
		},
		{
			Name: "ColumnSpanFixed Is Lower Bounded by Form Columns",
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
				FormInput("Name").ColumnSpanFixed(-1),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-1"},
					Closest:  "[data-grid-item]",
				},
			},
		},

		// Column Span Dynamic
		{
			Name: "ColumnSpan",
			Form: Form("name", d).SchemaColumnsFixed(10).Schema(
				FormInput("Name").ColumnSpan(map[string]int{
					"xs": 2,
					"md": 5,
					"lg": 8,
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-2", "md:col-span-5", "lg:col-span-8"},
					Closest:  "[data-grid-item]",
				},
			},
		},
		{
			Name: "ColumnSpanFn",
			Form: Form("name", d).SchemaColumnsFixed(10).Schema(
				FormInput("Name").ColumnSpanFn(func(ctx *ctxform.Field[BasicModel]) (map[string]int, error) {
					return map[string]int{
						"xs": 2,
						"md": 5,
						"lg": 8,
					}, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-2", "md:col-span-5", "lg:col-span-8"},
					Closest:  "[data-grid-item]",
				},
			},
		},
		{
			Name: "ColumnSpan Bounded by form columns",
			Form: Form("name", d).SchemaColumns(map[string]int{
				"xs": 1,
				"md": 6,
				"lg": 7,
			}).Schema(
				FormInput("Name").ColumnSpanFn(func(ctx *ctxform.Field[BasicModel]) (map[string]int, error) {
					return map[string]int{
						"xs": 2,
						"md": 5,
						"lg": 8,
					}, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-1", "md:col-span-5", "lg:col-span-7"},
					Closest:  "[data-grid-item]",
				},
			},
		},

		// Column Span Full
		{
			Name: "ColumnSpanFull with dynamic columns",
			Form: Form("name", d).SchemaColumns(map[string]int{
				"xs": 1,
				"md": 6,
				"lg": 7,
			}).Schema(
				FormInput("Name").ColumnSpanFull(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-1", "md:col-span-6", "lg:col-span-7"},
					Closest:  "[data-grid-item]",
				},
			},
		},
		{
			Name: "ColumnSpanFull with fixed columns",
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
				FormInput("Name").ColumnSpanFull(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Classes:  []string{"col-span-2"},
					Closest:  "[data-grid-item]",
				},
			},
		},

		// Mutate State Before Fill
		{
			Name: "Mutate State Before Fill",
			Form: Form("name", d).Schema(
				FormInput("Name").MutateStateBeforeFill(func(state string, ctx *ctxform.Field[BasicModel]) (string, error) {
					if len(state) == 0 {
						return "Apple", nil
					}
					return state + "Apple", nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":    "Name",
						"type":  "text",
						"value": "Apple",
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			execute(t, tt)
		})
	}
}
