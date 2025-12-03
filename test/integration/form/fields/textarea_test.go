package fields_test

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
)

func TestTextArea(t *testing.T) {
	setup()
	d := getDriver()
	selector := "textarea[name='Name']"
	tests := []FormTestCase{
		///
		/// Common Tests
		///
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
						"type": "text",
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
						"id":         "Name",
						"type":       "text",
						"hx-post":    "/create/form/live",
						"hx-trigger": "input changed delay:500ms",
						"hx-swap":    "morph",
						"hx-ext":     "alpine-morph",
						"hx-target":  "form",
					},
				},
			},
		},
		{
			Name: "LiveFn True",
			Form: Form("name", d).Schema(
				FormTextArea("Name").LiveFn(func(ctx *context.FieldContext[BasicModel]) bool {
					return true
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":         "Name",
						"type":       "text",
						"hx-post":    "/create/form/live",
						"hx-trigger": "input changed delay:500ms",
						"hx-swap":    "morph",
						"hx-ext":     "alpine-morph",
						"hx-target":  "form",
					},
				},
			},
		},
		{
			Name: "LiveFn False",
			Form: Form("name", d).Schema(
				FormTextArea("Name").LiveFn(func(ctx *context.FieldContext[BasicModel]) bool {
					return false
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":   "Name",
						"type": "text",
					},
					MissingAttributes: collections.SetOf[string]("hx-post", "hx-trigger", "hx-swap", "hx-ext", "hx-target"),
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
				FormTextArea("Name").AttributesFn(func(ctx *context.FieldContext[BasicModel]) templ.Attributes {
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

		// Debounce
		{
			Name: "Debounce",
			Form: Form("name", d).Schema(
				FormTextArea("Name").Debounce(750).Live(),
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
				FormTextArea("Name").DebounceFn(func(ctx *context.FieldContext[BasicModel]) uint {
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
				FormTextArea("Name").LabelFn(func(ctx *context.FieldContext[BasicModel]) string {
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
						"id":     "Name",
						"type":   "text",
						":value": "'Apple'",
					},
				},
			},
		},
		{
			Name: "DefaultValueFn",
			Form: Form("name", d).Schema(
				FormTextArea("Name").DefaultValueFn(func(ctx *context.FieldContext[BasicModel]) string {
					return "Apple"
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":     "Name",
						"type":   "text",
						":value": "'Apple'",
					},
				},
			},
		},

		// Default Value Arr
		{
			Name: "DefaultArrValue",
			Form: Form("name", d).Schema(
				FormTextArea("Name").DefaultArrValue([]string{"Apple"}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":     "Name",
						"type":   "text",
						":value": "'Apple'",
					},
				},
			},
		},
		{
			Name: "DefaultArrValueFn",
			Form: Form("name", d).Schema(
				FormTextArea("Name").DefaultArrValueFn(func(ctx *context.FieldContext[BasicModel]) []string {
					return []string{"Apple"}
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":     "Name",
						"type":   "text",
						":value": "'Apple'",
					},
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
				FormTextArea("Name").DisabledFn(func(ctx *context.FieldContext[BasicModel]) bool {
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
				FormTextArea("Name").DisabledFn(func(ctx *context.FieldContext[BasicModel]) bool {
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
				FormTextArea("Name").ReadOnlyFn(func(ctx *context.FieldContext[BasicModel]) bool {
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
				FormTextArea("Name").ReadOnlyFn(func(ctx *context.FieldContext[BasicModel]) bool {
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
			Form: Form("name", d).FixedColumns(2).Schema(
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
			Form: Form("name", d).FixedColumns(2).Schema(
				FormTextArea("Name").ColumnSpanFixedFn(func(ctx *context.FieldContext[BasicModel]) int {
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
			Form: Form("name", d).FixedColumns(2).Schema(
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
			Form: Form("name", d).FixedColumns(2).Schema(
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
			Form: Form("name", d).FixedColumns(10).Schema(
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
			Form: Form("name", d).FixedColumns(10).Schema(
				FormTextArea("Name").ColumnSpanFn(func(ctx *context.FieldContext[BasicModel]) map[string]int {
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
			Form: Form("name", d).Columns(map[string]int{
				"xs": 1,
				"md": 6,
				"lg": 7,
			}).Schema(
				FormTextArea("Name").ColumnSpanFn(func(ctx *context.FieldContext[BasicModel]) map[string]int {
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
			Form: Form("name", d).Columns(map[string]int{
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
			Form: Form("name", d).FixedColumns(2).Schema(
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
				FormTextArea("Name").MutateStateBeforeFill(func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error) {
					if len(state) == 0 {
						return []string{"Apple"}, nil
					}
					return []string{state[0] + "Apple"}, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":     "Name",
						"type":   "text",
						":value": "'Apple'",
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
