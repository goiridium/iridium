package context

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJoinPanelPath(t *testing.T) {
	cases := []struct {
		name      string
		panelPath string
		relative  string
		want      string
	}{
		{"missing leading slash", "/admin", "settings", "/admin/settings"},
		{"leading slash on relative", "/admin", "/settings", "/admin/settings"},
		{"trailing slash on panel", "/admin/", "settings", "/admin/settings"},
		{"trailing slash on relative", "/admin", "settings/", "/admin/settings"},
		{"both slashes", "/admin/", "/settings/", "/admin/settings"},
		{"empty panel path", "", "settings", "/settings"},
		{"empty panel path with slash", "", "/settings", "/settings"},
		{"empty relative", "/admin", "", "/admin"},
		{"both empty", "", "", "/"},
		{"nested relative", "/admin", "users/edit", "/admin/users/edit"},
		{"query string preserved", "/admin", "settings?tab=2", "/admin/settings?tab=2"},
		{"query string with leading slash", "/admin", "/settings?tab=2", "/admin/settings?tab=2"},
		{"fragment preserved", "/admin", "settings#section", "/admin/settings#section"},
		{"trailing slash before query", "/admin", "settings/?tab=2", "/admin/settings?tab=2"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := joinPanelPath(tc.panelPath, tc.relative)
			if got != tc.want {
				t.Errorf("joinPanelPath(%q, %q) = %q, want %q", tc.panelPath, tc.relative, got, tc.want)
			}
		})
	}
}

func TestRouteParameterAccess(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.SetPathValue("headend", "3")
	ctx := NewContext(request, httptest.NewRecorder())

	if got := ctx.Param("headend"); got != "3" {
		t.Fatalf("Param() = %q, want 3", got)
	}
	value, err := ctx.IntParam("headend", 0, 7)
	if err != nil {
		t.Fatal(err)
	}
	if value != 3 {
		t.Fatalf("IntParam() = %d, want 3", value)
	}

	_, err = ctx.IntParam("headend", 4, 7)
	if err == nil {
		t.Fatal("expected an out-of-range parameter error")
	}
	statusError, ok := err.(interface{ HTTPStatus() int })
	if !ok || statusError.HTTPStatus() != http.StatusNotFound {
		t.Fatalf("expected a 404-compatible parameter error, got %v", err)
	}
}

func TestRouteParameterAccessHandlesNilRequest(t *testing.T) {
	ctx := NewContext(nil, nil)
	if got := ctx.Param("headend"); got != "" {
		t.Fatalf("Param() = %q, want an empty value", got)
	}
	if _, err := ctx.IntParam("headend", 0, 7); err == nil {
		t.Fatal("expected a missing integer parameter error")
	}
}

func TestRefreshNavigationAppendsHXTrigger(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/admin/action", nil)
	response := httptest.NewRecorder()
	ctx := NewContext(request, response)
	ctx.AppendHXTrigger("existing-event", map[string]string{"status": "ready"})

	ctx.RefreshNavigation()

	header := response.Header().Get("HX-Trigger")
	if !strings.Contains(header, `"existing-event":{"status":"ready"}`) {
		t.Fatalf("expected existing trigger to be preserved, got %s", header)
	}
	if !strings.Contains(header, `"iridium-nav-refresh":{}`) {
		t.Fatalf("expected navigation refresh trigger with an object detail, got %s", header)
	}
}

func TestReloadMorphsContentInPlace(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/admin/original", nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-Url", "http://localhost:3333/admin/original")
	response := httptest.NewRecorder()
	ctx := NewContext(request, response)

	ctx.Reload()

	location := response.Header().Get("HX-Location")
	var payload map[string]string
	if err := json.Unmarshal([]byte(location), &payload); err != nil {
		t.Fatalf("expected JSON HX-Location, got %q: %v", location, err)
	}
	if payload["target"] != "#content" {
		t.Fatalf("expected target #content, got %q", payload["target"])
	}
	// #content must be preserved across the reload. innerMorph morphs the
	// target's children; outerMorph would morph the target itself against a
	// partial (shell-less) response and drop #content from the DOM.
	if payload["swap"] != "innerMorph" {
		t.Fatalf("expected swap innerMorph, got %q", payload["swap"])
	}
}
