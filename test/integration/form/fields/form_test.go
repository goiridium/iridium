package fields_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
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

func GenerateSharedSpecs[C any](
	componentName string,
	selector string,
	baseFactory func(name string) C, // How to make a "fresh" component
	// Adapters: How to apply specific traits to THIS component type
	makeLive func(C) SharedMethods,
	makeLiveFn func(C, func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods,
	makeRequired func(C) SharedMethods,
	makeLabel func(C, string) SharedMethods,
) []FormTestCase {

	// Standard setup for all tests
	d := arraydriver.NewArrayDriver[BasicModel]([]BasicModel{{Id: 1, Name: "Apple"}})

	var specs []FormTestCase

	// --- SHARED TEST: LIVE ---
	if makeLive != nil {
		specs = append(specs, FormTestCase{
			Name: componentName + " - Shared Live Implementation",
			Form: Form("name", d).Schema(
				makeLive(baseFactory("Name")), // Create and Modify
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"id":         "Name",
						"hx-post":    "/create/form/live",
						"hx-trigger": "input changed delay:500ms", // Verify this trigger is correct for all types
						"hx-swap":    "morph",
					},
				},
			},
		})
	}

	// --- SHARED TEST: REQUIRED ---
	if makeRequired != nil {
		specs = append(specs, FormTestCase{
			Name: componentName + " - Shared Required",
			Form: Form("name", d).Schema(
				makeRequired(baseFactory("Name")),
			),
			Checks: []ElementCheck{
				{
					Selector: selector,
					Attributes: map[string]string{
						"required": "",
					},
				},
			},
		})
	}

	// --- SHARED TEST: LABEL ---
	if makeLabel != nil {
		specs = append(specs, FormTestCase{
			Name: componentName + " - Shared Label",
			Form: Form("name", d).Schema(
				makeLabel(baseFactory("Name"), "Custom Label"),
			),
			Checks: []ElementCheck{
				{
					Selector: "label[for='Name']", // Assuming label logic is consistent
					Text:     "Custom Label",
				},
			},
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

	// 1. Define your manual specific tests
	tests := []FormTestCase{
		// ... any specific edge cases unique to one component ...
	}

	tests = append(tests, GenerateSharedSpecs[*components.InputResolvable[BasicModel]](
		"Input",
		"input[name='Name']",
		func(name string) *components.InputResolvable[BasicModel] { return FormInput(name) },
		func(c *components.InputResolvable[BasicModel]) SharedMethods {
			return c.Live()
		},
		func(c *components.InputResolvable[BasicModel], fn func(ctx *context.FieldContext[BasicModel]) bool) SharedMethods {
			return c.LiveFn(fn)
		},
		func(c *components.InputResolvable[BasicModel]) SharedMethods {
			return c.Required()
		},
		func(c *components.InputResolvable[BasicModel], l string) SharedMethods {
			return c.Label(l)
		},
	)...)

	// 5. Run them all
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
