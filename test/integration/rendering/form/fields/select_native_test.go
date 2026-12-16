package fields_test

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
)

func TestFormSelectNative(t *testing.T) {
	setup()
	d := getDriver()
	selector := "select[name='Name']"
	formSelect := func() *fields.SelectResolvable[BasicModel] {
		return FormSelect("Name").Native()
	}
	tests := []FormTestCase{
		// /
		// / Common Tests
		// /
		{
			Name: "Standard RenderInputTests Render",
			Form: Form("name", d).Schema(
				formSelect(),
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
				formSelect().Live(),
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
				formSelect().LiveFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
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
				formSelect().LiveFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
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
				formSelect().Attributes(templ.Attributes{
					"hello":  "world",
					"@click": "console.log('clicked')",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":     "Name",
						"name":   "Name",
						"hello":  "world",
						"@click": "console.log('clicked')",
					},
				},
			},
		},
		{
			Name: "User attributes override built-in attributes",
			Form: Form("name", d).Schema(
				formSelect().Live().Attributes(templ.Attributes{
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
				formSelect().AttributesFn(func(ctx *ctxform.Field[BasicModel]) (templ.Attributes, error) {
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

		// // Debounce
		// {
		//	Name: "Debounce",
		//	Form: Form("name", d).Schema(
		//		formSelect().Debounce(750).Live(),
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
		// },
		// {
		//	Name: "DebounceFn",
		//	Form: Form("name", d).Schema(
		//		formSelect().DebounceFn(func(ctx *ctxform.Field[BasicModel]) uint {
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
		// },

		// Required
		{
			Name: "Required",
			Form: Form("name", d).Schema(
				formSelect().Required(),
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
				formSelect().Label("Name"),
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
				formSelect().LabelFn(func(ctx *ctxform.Field[BasicModel]) (string, error) {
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
				// 1. Ensure you have Options defined so the value "on" can actually be matched
				formSelect().DefaultValue("on").OptionsUnordered(map[string]string{
					"on":  "On Label",
					"off": "Off Label",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "select[name='Name'] option[value='on']",

					Attributes: map[string]string{
						"value":    "on",
						"selected": "",
					},
					Text: "On Label",
				},
			},
		},
		{
			Name: "DefaultValueFn",
			Form: Form("name", d).Schema(
				formSelect().DefaultValueFn(func(ctx *ctxform.Field[BasicModel]) (string, error) {
					return "on", nil
				}).OptionsUnordered(map[string]string{
					"on":  "On Label",
					"off": "Off Label",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "select[name='Name'] option[value='on']",
					Attributes: map[string]string{
						"value":    "on",
						"selected": "",
					},
					Text: "On Label",
				},
			},
		},
		{
			Name: "DisabledOptions",
			Form: Form("name", d).Schema(
				formSelect().OptionsUnordered(map[string]string{
					"on":  "On Label",
					"off": "Off Label",
				}).DisabledOptions([]string{"off"}),
			),
			Checks: []ElementCheck{
				{
					Selector: "select[name='Name'] option[value='off']",
					Attributes: map[string]string{
						"disabled": "",
					},
				},
				{
					Selector:          "select[name='Name'] option[value='on']",
					MissingAttributes: collections.SetOf[string]("disabled"),
				},
			},
		},
		{
			Name: "DisabledOptionsFn",
			Form: Form("name", d).Schema(
				formSelect().OptionsUnordered(map[string]string{
					"on":  "On Label",
					"off": "Off Label",
				}).DisabledOptionsFn(func(ctx *ctxform.Field[BasicModel]) ([]string, error) {
					return []string{"off"}, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "select[name='Name'] option[value='off']",
					Attributes: map[string]string{
						"disabled": "",
					},
				},
			},
		},
		// Disabled
		{
			Name: "Disabled",
			Form: Form("name", d).Schema(
				formSelect().Disabled(),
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
				formSelect().DisabledFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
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
				formSelect().DisabledFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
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
				formSelect().ReadOnly(),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[readonly][id='Name']",
				},
				{
					Selector: "input[type='hidden'][name='Name']",
				},
				{
					Selector: selector,
					Missing:  true,
				},
			},
		},
		{
			Name: "ReadonlyFn True",
			Form: Form("name", d).Schema(
				formSelect().ReadOnlyFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return true, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[readonly][id='Name']",
				},
				{
					Selector: "input[type='hidden'][name='Name']",
				},
				{
					Selector: selector,
					Missing:  true,
				},
			},
		},
		{
			Name: "ReadonlyFn False",
			Form: Form("name", d).Schema(
				formSelect().ReadOnlyFn(func(ctx *ctxform.Field[BasicModel]) (bool, error) {
					return false, nil
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id": "Name",
					},
				},
			},
		},
		{
			Name: "Readonly includes default value",
			Form: Form("name", d).Schema(
				formSelect().ReadOnly().DefaultValue("apple").OptionsUnordered(map[string]string{
					"apple":  "Apple",
					"banana": "Banana",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "input[readonly][id='Name']",
					Attributes: map[string]string{
						"value": "Apple",
					},
				},
				{
					Selector: "input[type='hidden'][name='Name']",
					Attributes: map[string]string{
						"value": "apple",
					},
				},
			},
		},

		// Column Span Fixed
		{
			Name: "ColumnSpanFixed",
			Form: Form("name", d).SchemaColumnsFixed(2).Schema(
				formSelect().ColumnSpanFixed(2),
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
				formSelect().ColumnSpanFixedFn(func(ctx *ctxform.Field[BasicModel]) (int, error) {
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
				formSelect().ColumnSpanFixed(3),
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
				formSelect().ColumnSpanFixed(-1),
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
				formSelect().ColumnSpan(map[string]int{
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
				formSelect().ColumnSpanFn(func(ctx *ctxform.Field[BasicModel]) (map[string]int, error) {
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
				formSelect().ColumnSpanFn(func(ctx *ctxform.Field[BasicModel]) (map[string]int, error) {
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
				formSelect().ColumnSpanFull(),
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
				formSelect().ColumnSpanFull(),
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
				formSelect().MutateStateBeforeFill(func(state string, ctx *ctxform.Field[BasicModel]) (string, error) {
					return "on", nil
				}).OptionsUnordered(map[string]string{
					"on":  "On Label",
					"off": "Off Label",
				}),
			),
			Checks: []ElementCheck{
				{
					Selector: "select[name='Name'] option[value='on']",
					Attributes: map[string]string{
						"value":    "on",
						"selected": "",
					},
					Text: "On Label",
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
