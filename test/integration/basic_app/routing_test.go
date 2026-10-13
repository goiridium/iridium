package basic_app_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/test/integration/basic_app/config"
)

func TestAllGeneralRoutes(t *testing.T) {
	mux := http.NewServeMux()

	_ = config.Run(mux)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
		expectedText   []string
	}{
		// Company
		{
			name:           "Company Page",
			path:           "/test/company",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Companies", "List of companies", "</table>"},
		},
		{
			name:           "Company View Page",
			path:           "/test/company/1/view",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Viewing #1 Company", "View a company", "</form>"},
		},
		{
			name:           "Company View Form",
			path:           "/test/company/1/view/form",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"</form>"},
		},
		{
			name:           "Company Create Page",
			path:           "/test/company/create",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Create Company", "Create a new company", "</form>"},
		},
		{
			name:           "Company Create Form",
			path:           "/test/company/create/form",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"</form>"},
		},
		{
			name:           "Company Edit Page",
			path:           "/test/company/1/edit",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Editing #1 Company", "Edit a company", "</form>"},
		},
		{
			name:           "Company Edit Form",
			path:           "/test/company/1/edit/form",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"</form>"},
		},

		// City
		{
			name:           "City List Page",
			path:           "/test/city",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Cities", "List of cities", "</table>"},
		},
		{
			name:           "City View Page",
			path:           "/test/city/1/view",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Viewing #1 City", "Viewing a city", "</form>"},
		},
		{
			name:           "City View Form",
			path:           "/test/company/1/view/form",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"</form>"},
		},
		{
			name:           "City Create Page",
			path:           "/test/city/create",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Create City", "Create a new city", "</form>"},
		},
		{
			name:           "City Create Form",
			path:           "/test/company/create/form",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"</form>"},
		},
		{
			name:           "City Edit Page",
			path:           "/test/city/1/edit",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Editing #1 City", "Editing a city", "</form>"},
		},
		{
			name:           "City Edit Form",
			path:           "/test/company/1/edit/form",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"</form>"},
		},

		// Errors
		{
			// A missing route outside a panel should return go's default 404
			name:           "Missing Page",
			path:           "/this-route-does-not-exist",
			expectedStatus: http.StatusNotFound,
			expectedText:   []string{"404 page not found"},
		},
		{
			// A missing route inside a panel is a 404 that still goes through
			// the panel's middleware, so it is the panel's not-found page
			// rather than Go's plain "404 page not found".
			name:           "Missing Panel Route",
			path:           "/test/this-route-does-not-exist",
			expectedStatus: http.StatusNotFound,
			expectedText:   []string{"Page not found"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			w := httptest.NewRecorder()

			// Execute request
			mux.ServeHTTP(w, req)

			// Check Status Code
			if w.Code != tc.expectedStatus {
				t.Errorf("Path %s: Expected status %d, got %d", tc.path, tc.expectedStatus, w.Code)
			}
			// Panel pages carry the security headers, as a new app's do.
			if w.Code == http.StatusOK && w.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
				t.Errorf("Path %s: X-Frame-Options = %q, want SAMEORIGIN", tc.path, w.Header().Get("X-Frame-Options"))
			}

			rawBody := w.Body.String()

			cleanBody := html.UnescapeString(rawBody)

			for _, text := range tc.expectedText {
				if !strings.Contains(cleanBody, text) {
					t.Errorf("Path %s: Expected body to contain %q.\nPreview: %s",
						tc.path, text, cleanBody[:min(len(cleanBody), 100)])
				}
			}
		})
	}
}

// The panel checks the CSRF token on every change, as a new app's does.
func TestPanelRefusesChangesWithoutACSRFToken(t *testing.T) {
	mux := http.NewServeMux()
	_ = config.Run(mux)

	req := httptest.NewRequest(http.MethodPost, "/test/city/create/form", strings.NewReader("Name=Paris"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("POST without a CSRF token = %d, want 403", w.Code)
	}
}

// A record's view page shows it read-only, like the ViewPage helper apps get
// from the alias generator; these were ordinary editable forms.
func TestViewPagesAreReadOnly(t *testing.T) {
	mux := http.NewServeMux()
	_ = config.Run(mux)

	nameInput := regexp.MustCompile(`<input[^>]*name="Name"[^>]*>`)
	disabled := regexp.MustCompile(`\sdisabled[\s=>/]`)
	for _, path := range []string{"/test/city/1/view", "/test/company/1/view"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		input := nameInput.FindString(w.Body.String())
		if input == "" {
			t.Fatalf("%s rendered no Name input (status %d)", path, w.Code)
		}
		if !disabled.MatchString(input) {
			t.Errorf("%s: the Name input is editable: %s", path, input)
		}
	}
}
