package form_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/driver/arraydriver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/iridium"
)

// ElementCheck defines expectations for the rendered HTML
type ElementCheck struct {
	Selector   string
	Attributes map[string]string // Exact match for attributes (e.g., hx-post)
	Classes    []string          // specific Tailwind classes that must exist (order agnostic)
	Text       string            // Optional inner text check
}

func TestFormConfiguration(t *testing.T) {
	// Setup Iridium basics
	batch.RegisterUserType[BasicModel]()
	iridium.InitDefaultBootstraps()

	d := arraydriver.NewArrayDriver[BasicModel]([]BasicModel{
		{Id: 1, Name: "Apple"},
	})

	tests := []struct {
		name   string
		form   *form.FormDefinition[BasicModel]
		checks []ElementCheck
	}{
		{
			name: "Standard Text Input",
			form: Form("name", d).Schema(
				FormInput("Name"),
			),
			checks: []ElementCheck{
				{
					Selector: "input[name='Name']",
					Attributes: map[string]string{
						"id":   "Name",
						"type": "text",
						"name": "Name",
					},
				},
			},
		},
		{
			name: "Live HTMX Input",
			form: Form("name", d).Schema(
				FormInput("Name").Live(),
			),
			checks: []ElementCheck{
				{
					Selector: "input[name='Name']",
					Attributes: map[string]string{
						"id":         "Name",
						"name":       "Name",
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
			name: "Adding attributes to the input",
			form: Form("name", d).Schema(
				FormInput("Name").Attributes(templ.Attributes{
					"hello":  "world",
					"@click": "console.log('clicked')",
				}),
			),
			checks: []ElementCheck{
				{
					Selector: "input[name='Name']",
					Attributes: map[string]string{
						"id":     "Name",
						"name":   "Name",
						"type":   "text",
						"hello":  "world",
						"@click": "console.log('clicked')",
					},
				},
			},
		},
		{
			name: "User attributes override built-in attributes",
			form: Form("name", d).Schema(
				FormInput("Name").Live().Attributes(templ.Attributes{
					"hx-post": "random-url",
				}),
			),
			checks: []ElementCheck{
				{
					Selector: "input[name='Name']",
					Attributes: map[string]string{
						"id":      "Name",
						"name":    "Name",
						"hx-post": "random-url",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Render logic
			mux := http.NewServeMux()
			registerNewForm(mux, tt.form)

			req := httptest.NewRequest(http.MethodGet, "/create/form", nil)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("Expected 200 OK, got %d", w.Code)
			}

			// 2. Assertions
			verifyHTML(t, w.Body.String(), tt.checks)
		})
	}
}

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

		// 2. Check Attributes (Exact Match)
		for key, expectedVal := range check.Attributes {
			actualVal, exists := selection.Attr(key)
			if !exists {
				t.Errorf("[%s] Missing attribute: %s", check.Selector, key)
			} else if actualVal != expectedVal {
				t.Errorf("[%s] Attribute %s mismatch.\nExpected: %q\nGot:      %q",
					check.Selector, key, expectedVal, actualVal)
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
