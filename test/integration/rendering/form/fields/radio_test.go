package fields_test

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
)

func TestFormRadio(t *testing.T) {
	setup()
	d := getDriver()
	selector := "fieldset[name='Name']"
	tests := []FormTestCase{
		// /
		// / Common Tests
		// /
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
						"id":                       "Name",
						"hx-post":                  "/create/form/live",
						"hx-trigger":               "change",
						"hx-swap":                  "outerMorph",
						"data-iridium-live-field":  "Name",
						"data-iridium-live-policy": "lock",
						"hx-target":                "closest form",
					},
				},
			},
		},
		{
			Name: "LiveFn True",
			Form: Form("name", d).Schema(
				FormRadio("Name").LiveFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return true, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":                       "Name",
						"hx-post":                  "/create/form/live",
						"hx-trigger":               "change",
						"hx-swap":                  "outerMorph",
						"data-iridium-live-field":  "Name",
						"data-iridium-live-policy": "lock",
						"hx-target":                "closest form",
					},
				},
			},
		},
		{
			Name: "LiveFn False",
			Form: Form("name", d).Schema(
				FormRadio("Name").LiveFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return false, nil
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
				FormRadio("Name").AttributesFn(func(ctx *ctxform.Field[BasicModel]) (templ.Attributes, error) {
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
					Selector: "label#Name-label",
					Text:     "Name",
				},
				{
					Selector:   selector,
					Attributes: map[string]string{"aria-labelledby": "Name-label"},
				},
			},
		},
		{
			Name: "LabelFn",
			Form: Form("name", d).Schema(
				FormRadio("Name").LabelFn(func(ctx *ctxform.Field[BasicModel]) (string, error) {
					return "What is good!", nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "label#Name-label",
					Text:     "What is good!",
				},
			},
		},

		// The radio shares the other fields' label row: its tooltip, its
		// description and, when required, the asterisk inside the label that
		// names the group.
		{
			Name: "Description",
			Form: Form("name", d).Schema(
				FormRadio("Name").Label("Name").Description("Pick one"),
			),
			Checks: []ElementCheck{
				{Selector: ".ir-field-label-row .ir-field-description", Text: "Pick one"},
			},
		},
		{
			Name: "Tooltip",
			Form: Form("name", d).Schema(
				FormRadio("Name").Label("Name").Tooltip("Why we ask"),
			),
			Checks: []ElementCheck{
				{Selector: "label#Name-label .ir-tooltip-wrapper"},
			},
		},
		{
			Name: "RequiredLabelNamesGroup",
			Form: Form("name", d).Schema(
				FormRadio("Name").Label("Name").Required(),
			),
			Checks: []ElementCheck{
				{Selector: "label#Name-label .ir-required-icon"},
				{Selector: selector, Attributes: map[string]string{"aria-labelledby": "Name-label"}},
				{Selector: "legend", Missing: true},
			},
		},
		{
			Name: "NoLabelNoName",
			Form: Form("name", d).Schema(
				FormRadio("Name").Label(""),
			),
			Checks: []ElementCheck{
				{Selector: selector, MissingAttributes: collections.SetOf[string]("aria-labelledby")},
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
				FormRadio("Name").DefaultValueFn(func(ctx *ctxform.Field[BasicModel]) (string, error) {
					return "Apple", nil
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
			Name: "DefaultValueArr",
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
			Name: "DefaultValueArrFn",
			Form: Form("name", d).Schema(
				FormRadio("Name").DefaultValueFn(func(ctx *ctxform.Field[BasicModel]) (string, error) {
					return "Apple", nil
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
				FormRadio("Name").DisabledFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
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
				FormRadio("Name").DisabledFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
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
				FormRadio("Name").ReadOnlyFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return true, nil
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
				FormRadio("Name").ReadOnlyFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return false, nil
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
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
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
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
				FormRadio("Name").ColumnSpanFixedFn(func(ctx *ctxform.Field[BasicModel]) (int, error) {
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
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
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
			Form: Form("name", d).SchemaColumnsFixed(10).Schema(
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
			Form: Form("name", d).SchemaColumnsFixed(10).Schema(
				FormRadio("Name").ColumnSpanFn(func(ctx *ctxform.Field[BasicModel]) (map[string]int, error) {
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
				FormRadio("Name").ColumnSpanFn(func(ctx *ctxform.Field[BasicModel]) (map[string]int, error) {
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
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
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
				FormRadio("Name").MutateStateBeforeFill(func(state string, ctx *ctxform.Field[BasicModel]) (string, error) {
					return "Apple", nil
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

		// Multiple
		{
			Name: "Multiple renders checkboxes",
			Form: Form("name", d).Schema(
				FormRadio("Name").Multiple().DefaultValueAs([]string{"Apple", "Orange"}).OptionsUnordered(map[string]string{
					"Apple":  "Apple",
					"Orange": "Orange",
					"Banana": "Banana",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"type":     "checkbox",
						"name":     "Name",
						"checked":  "",
						":checked": "true",
					},
				},
				{
					Selector: "input[value='Orange']",
					Attributes: map[string]string{
						"type":     "checkbox",
						"name":     "Name",
						"checked":  "",
						":checked": "true",
					},
				},
				{
					Selector: "input[value='Banana']",
					Attributes: map[string]string{
						"type":     "checkbox",
						"name":     "Name",
						":checked": "false",
					},
					MissingAttributes: collections.SetOf[string]("checked"),
				},
			},
		},
		{
			Name: "Multiple Required does not set required on inputs",
			Form: Form("name", d).Schema(
				FormRadio("Name").Multiple().Required().OptionsUnordered(map[string]string{
					"Apple":  "Apple",
					"Orange": "Orange",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[value='Apple']",
					Attributes: map[string]string{
						"type": "checkbox",
					},
					MissingAttributes: collections.SetOf[string]("required"),
				},
				{
					Selector: "input[value='Orange']",
					Attributes: map[string]string{
						"type": "checkbox",
					},
					MissingAttributes: collections.SetOf[string]("required"),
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
