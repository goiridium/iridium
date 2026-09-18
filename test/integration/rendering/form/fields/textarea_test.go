package fields_test

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func TestTextArea(t *testing.T) {
	setup()
	d := getDriver()
	selector := "textarea[name='Name']"
	tests := []FormTestCase{
		// /
		// / Common Tests
		// /
		{
			Name: "Standard RenderInputTests Render",
			Form: Form("name", d).Schema(
				FormTextArea("Name"),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":   "Name",
						"name": "Name",
					},
				},
			},
		},

		// Live
		{
			Name: "Live",
			Form: Form("name", d).Schema(
				FormTextArea("Name").Live(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":                      "Name",
						"hx-post":                 "/create/form/live",
						"hx-trigger":              "input changed delay:500ms",
						"hx-swap":                 "outerMorph",
						"data-iridium-live-field": "Name",
						"data-iridium-live-policy": "replace",
						"hx-sync":                 "this:replace",
						"hx-target":               "closest form",
					},
				},
			},
		},
		{
			Name: "LiveFn True",
			Form: Form("name", d).Schema(
				FormTextArea("Name").LiveFn(func(ctx *ctxForm.Field[BasicModel]) bool {
					return true
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":                      "Name",
						"hx-post":                 "/create/form/live",
						"hx-trigger":              "input changed delay:500ms",
						"hx-swap":                 "outerMorph",
						"data-iridium-live-field": "Name",
						"data-iridium-live-policy": "replace",
						"hx-sync":                 "this:replace",
						"hx-target":               "closest form",
					},
				},
			},
		},
		{
			Name: "LiveFn False",
			Form: Form("name", d).Schema(
				FormTextArea("Name").LiveFn(func(ctx *ctxForm.Field[BasicModel]) bool {
					return false
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
					MissingAttributes: collections.SetOf[string]("data-iridium-live-field", "data-iridium-live-policy", "hx-post", "hx-sync", "hx-trigger", "hx-swap", "hx-target"),
				},
			},
		},

		// Attributes
		{
			Name: "Adding attributes to the input",
			Form: Form("name", d).Schema(
				FormTextArea("Name").Attributes(templ.Attributes{
					"hello":  "world",
					"@click": "console.log('clicked')",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":     "Name",
						"hello":  "world",
						"@click": "console.log('clicked')",
					},
				},
			},
		},
		{
			Name: "User attributes override built-in attributes",
			Form: Form("name", d).Schema(
				FormTextArea("Name").Live().Attributes(templ.Attributes{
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
				FormTextArea("Name").AttributesFn(func(ctx *ctxForm.Field[BasicModel]) templ.Attributes {
					return templ.Attributes{"hx-post": "random-url"}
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
			Name: "Rows",
			Form: Form("name", d).Schema(
				FormTextArea("Name").Rows(30),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"rows": "30",
					},
				},
			},
		},
		{
			Name: "RowsFn",
			Form: Form("name", d).Schema(
				FormTextArea("Name").RowsFn(func(ctx *ctxForm.Field[BasicModel]) uint {
					return 12
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"rows": "12",
					},
				},
			},
		},
		{
			Name: "MaxLength and MinLength",
			Form: Form("name", d).Schema(
				FormTextArea("Name").
					MaxLength(250).
					MinLength(10),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"maxlength": "250",
						"minlength": "10",
					},
				},
			},
		},

		// Debounce
		{
			Name: "Debounce",
			Form: Form("name", d).Schema(
				FormTextArea("Name").DebounceMs(750).Live(),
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
				FormTextArea("Name").DebounceMsFn(func(ctx *ctxForm.Field[BasicModel]) uint {
					return 234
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
				FormTextArea("Name").Required(),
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

		// Label
		{
			Name: "Label",
			Form: Form("name", d).Schema(
				FormTextArea("Name").Label("Name"),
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
				FormTextArea("Name").LabelFn(func(ctx *ctxForm.Field[BasicModel]) string {
					return "What is good!"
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
				FormTextArea("Name").DefaultValue("Apple"),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
					Text: "Apple",
				},
			},
		},
		{
			Name: "DefaultValueFn",
			Form: Form("name", d).Schema(
				FormTextArea("Name").DefaultValueFn(func(ctx *ctxForm.Field[BasicModel]) string {
					return "Apple"
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
					Text: "Apple",
				},
			},
		},

		// Default Value Arr
		{
			Name: "DefaultValueArr",
			Form: Form("name", d).Schema(
				FormTextArea("Name").DefaultValue("Apple"),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
					Text: "Apple",
				},
			},
		},
		{
			Name: "DefaultValueArrFn",
			Form: Form("name", d).Schema(
				FormTextArea("Name").DefaultValueFn(func(ctx *ctxForm.Field[BasicModel]) string {
					return "Apple"
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
					Text: "Apple",
				},
			},
		},

		// Disabled
		{
			Name: "Disabled",
			Form: Form("name", d).Schema(
				FormTextArea("Name").Disabled(),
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
				FormTextArea("Name").DisabledFn(func(ctx *ctxForm.Field[BasicModel]) bool {
					return true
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
				FormTextArea("Name").DisabledFn(func(ctx *ctxForm.Field[BasicModel]) bool {
					return false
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
				FormTextArea("Name").ReadOnly(),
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
				FormTextArea("Name").ReadOnlyFn(func(ctx *ctxForm.Field[BasicModel]) bool {
					return true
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
				FormTextArea("Name").ReadOnlyFn(func(ctx *ctxForm.Field[BasicModel]) bool {
					return false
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
				FormTextArea("Name").ColumnSpanFixed(2),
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
				FormTextArea("Name").ColumnSpanFixedFn(func(ctx *ctxForm.Field[BasicModel]) int {
					return 2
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
				FormTextArea("Name").ColumnSpanFixed(3),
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
				FormTextArea("Name").ColumnSpanFixed(-1),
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
				FormTextArea("Name").ColumnSpan(map[string]int{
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
				FormTextArea("Name").ColumnSpanFn(func(ctx *ctxForm.Field[BasicModel]) map[string]int {
					return map[string]int{
						"xs": 2,
						"md": 5,
						"lg": 8,
					}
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
				FormTextArea("Name").ColumnSpanFn(func(ctx *ctxForm.Field[BasicModel]) map[string]int {
					return map[string]int{
						"xs": 2,
						"md": 5,
						"lg": 8,
					}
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
				FormTextArea("Name").ColumnSpanFull(),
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
				FormTextArea("Name").ColumnSpanFull(),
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
				FormTextArea("Name").MutateStateBeforeFill(func(state string, ctx *ctxForm.Field[BasicModel]) (string, error) {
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
						"id": "Name",
					},
					Text: "Apple",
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
