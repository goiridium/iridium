package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/test/integration/app/config"
)

func TestAllRoutes(t *testing.T) {
	mux := http.NewServeMux()

	_ = config.Run(mux)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
		expectedText   []string
	}{
		{
			name:           "Company Page",
			path:           "/test/company",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Company", "Details", "Table"},
		},
		{
			name:           "Dashboard",
			path:           "/admin/dashboard",
			expectedStatus: http.StatusOK,
			expectedText:   []string{"Welcome", "Stats"},
		},
		{
			name:           "Missing Page",
			path:           "/this-route-does-not-exist",
			expectedStatus: http.StatusNotFound,
			expectedText:   []string{"404", "Not Found"},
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

			// Check Body Content
			body := w.Body.String()
			for _, text := range tc.expectedText {
				if !strings.Contains(body, text) {
					t.Errorf("Path %s: Expected body to contain %q, but it didn't.\nResponse Body Preview: %s",
						tc.path, text, body[:min(len(body), 100)])
				}
			}
		})
	}
}
