package fields_test

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
)

func TestFormRadio(t *testing.T) {
	setup()
	d := getDriver()
	selector := "fieldset[name='Name']"
	tests := []FormTestCase{
		///
		/// Common Tests
		///
		{
			Name: "Standard RenderInputTests Render",
			Form: Form("name", d).Schema(
				FormRadio("Name"),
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
				FormRadio("Name").Live(),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":         "Name",
						"hx-post":    "/create/form/live",
						"hx-trigger": "change",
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
				FormRadio("Name").LiveFn(func(ctx *context.FieldContext[BasicModel]) bool {
					return true
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":         "Name",
						"hx-post":    "/create/form/live",
						"hx-trigger": "change",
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
				FormRadio("Name").LiveFn(func(ctx *context.FieldContext[BasicModel]) bool {
					return false
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
					MissingAttributes: collections.SetOf[string]("hx-post", "hx-trigger", "hx-swap", "hx-ext", "hx-target"),
				},
			},
		},

		// Attributes
		{
			Name: "Adding attributes to the input",
			Form: Form("name", d).Schema(
				FormRadio("Name").Attributes(templ.Attributes{
					"hello":  "world",
					"@click": "console.log('clicked')",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",

						"hello":  "world",
						"@click": "console.log('clicked')",
					},
				},
			},
		},
		{
			Name: "User attributes override built-in attributes",
			Form: Form("name", d).Schema(
				FormRadio("Name").Live().Attributes(templ.Attributes{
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
				FormRadio("Name").AttributesFn(func(ctx *context.FieldContext[BasicModel]) templ.Attributes {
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

		//// Debounce
		//{
		//	Name: "Debounce",
		//	Form: Form("name", d).Schema(
		//		FormRadio("Name").Debounce(750).Live(),
		//	),
		//	Checks: []ElementCheck{
		//		{
		//			Selector: selector,
		//			Attributes: map[string]string{
		//				"id":         "Name",
		//				"hx-trigger": "input changed delay:750ms",
		//			},
		//		},
		//	},
		//},
		//{
		//	Name: "DebounceFn",
		//	Form: Form("name", d).Schema(
		//		FormRadio("Name").DebounceFn(func(ctx *context.FieldContext[BasicModel]) uint {
		//			return 234
		//		}).Live(),
		//	),
		//	Checks: []ElementCheck{
		//		{
		//			Selector: selector,
		//			Attributes: map[string]string{
		//				"id":         "Name",
		//				"hx-trigger": "input changed delay:234ms",
		//			},
		//		},
		//	},
		//},

		// Required
		{
			Name: "Required",
			Form: Form("name", d).Schema(
				FormRadio("Name").Required().OptionsUnordered(map[string]string{
					"Apple":  "Apple",
					"Orange": "Orange",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
				},
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"required": "",
					},
				},
				{
					Selector: "input[value='Orange']",
					Attributes: map[string]string{
						"required": "",
					},
				},
			},
		},

		// Label
		{
			Name: "Label",
			Form: Form("name", d).Schema(
				FormRadio("Name").Label("Name"),
			),
			Checks: []ElementCheck{
				{
					Selector: "legend",
					Text:     "Name",
				},
			},
		},
		{
			Name: "LabelFn",
			Form: Form("name", d).Schema(
				FormRadio("Name").LabelFn(func(ctx *context.FieldContext[BasicModel]) string {
					return "What is good!"
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "legend",
					Text:     "What is good!",
				},
			},
		},

		// Default Value
		{
			Name: "DefaultValue",
			Form: Form("name", d).Schema(
				FormRadio("Name").DefaultValue("Apple").OptionsUnordered(map[string]string{
					"Apple":  "Apple",
					"Orange": "Orange",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"checked":  "",
						":checked": "true",
					},
				},
				{
					Selector: "input[value='Orange']",
					Attributes: map[string]string{
						":checked": "false",
					},
					MissingAttributes: collections.SetOf[string]("checked"),
				},
			},
		},
		{
			Name: "DefaultValueFn",
			Form: Form("name", d).Schema(
				FormRadio("Name").DefaultValueFn(func(ctx *context.FieldContext[BasicModel]) string {
					return "Apple"
				}).OptionsUnordered(map[string]string{
					"Apple":  "Apple",
					"Orange": "Orange",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"checked":  "",
						":checked": "true",
					},
				},
				{
					Selector: "input[value='Orange']",
					Attributes: map[string]string{
						":checked": "false",
					},
					MissingAttributes: collections.SetOf[string]("checked"),
				},
			},
		},
		// Default Value Arr
		{
			Name: "DefaultArrValue",
			Form: Form("name", d).Schema(
				FormRadio("Name").DefaultArrValue([]string{"Apple"}).OptionsUnordered(map[string]string{
					"Apple":  "Apple",
					"Orange": "Orange",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"checked":  "",
						":checked": "true",
					},
				},
				{
					Selector: "input[value='Orange']",
					Attributes: map[string]string{
						":checked": "false",
					},
					MissingAttributes: collections.SetOf[string]("checked"),
				},
			},
		},
		{
			Name: "DefaultArrValueFn",
			Form: Form("name", d).Schema(
				FormRadio("Name").DefaultArrValueFn(func(ctx *context.FieldContext[BasicModel]) []string {
					return []string{"Apple"}
				}).OptionsUnordered(map[string]string{
					"Apple":  "Apple",
					"Orange": "Orange",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"checked":  "",
						":checked": "true",
					},
				},
				{
					Selector: "input[value='Orange']",
					Attributes: map[string]string{
						":checked": "false",
					},
					MissingAttributes: collections.SetOf[string]("checked"),
				},
			},
		},

		// Disabled
		{
			Name: "Disabled",
			Form: Form("name", d).Schema(
				FormRadio("Name").Disabled(),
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
				FormRadio("Name").DisabledFn(func(ctx *context.FieldContext[BasicModel]) bool {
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
				FormRadio("Name").DisabledFn(func(ctx *context.FieldContext[BasicModel]) bool {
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
				// We must add options so an input actually renders to be tested
				FormRadio("Name").ReadOnly().OptionsUnordered(map[string]string{
					"Apple": "Apple",
				}),
			),
			Checks: []ElementCheck{
				{
					// Target the specific input value
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"data-readonly": "true",
						"tabindex":      "-1",
						"name":          "Name",
					},
				},
			},
		},
		// Readonly Function
		{
			Name: "ReadonlyFn True",
			Form: Form("name", d).Schema(
				FormRadio("Name").ReadOnlyFn(func(ctx *context.FieldContext[BasicModel]) bool {
					return true
				}).OptionsUnordered(map[string]string{
					"Apple": "Apple",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"data-readonly": "true",
						"tabindex":      "-1",
						"name":          "Name",
					},
				},
			},
		},
		{
			Name: "ReadonlyFn False",
			Form: Form("name", d).Schema(
				FormRadio("Name").ReadOnlyFn(func(ctx *context.FieldContext[BasicModel]) bool {
					return false
				}).OptionsUnordered(map[string]string{
					"Apple": "Apple",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"name": "Name",
					},
					MissingAttributes: collections.SetOf[string]("data-readonly", "tabindex"),
				},
			},
		},

		// Column Span Fixed
		{
			Name: "ColumnSpanFixed",
			Form: Form("name", d).FixedColumns(2).Schema(
				FormRadio("Name").ColumnSpanFixed(2),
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
				FormRadio("Name").ColumnSpanFixedFn(func(ctx *context.FieldContext[BasicModel]) int {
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
				FormRadio("Name").ColumnSpanFixed(3),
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
				FormRadio("Name").ColumnSpanFixed(-1),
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
				FormRadio("Name").ColumnSpan(map[string]int{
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
				FormRadio("Name").ColumnSpanFn(func(ctx *context.FieldContext[BasicModel]) map[string]int {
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
				FormRadio("Name").ColumnSpanFn(func(ctx *context.FieldContext[BasicModel]) map[string]int {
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
				FormRadio("Name").ColumnSpanFull(),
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
				FormRadio("Name").ColumnSpanFull(),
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
				FormRadio("Name").MutateStateBeforeFill(func(state []string, ctx *context.FieldContext[BasicModel]) ([]string, error) {
					return []string{"Apple"}, nil
				}).OptionsUnordered(map[string]string{
					"Apple":  "Apple",
					"Orange": "Orange",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"name":     "Name",
						"checked":  "",
						":checked": "true",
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
