package context

import (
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
	if !strings.Contains(header, `"iridium-nav-refresh":null`) {
		t.Fatalf("expected navigation refresh trigger, got %s", header)
	}
}
