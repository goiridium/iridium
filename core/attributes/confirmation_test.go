package attributes

import (
	"strings"
	"testing"
)

// htmx 4 runs an hx-confirm value that starts with js: or javascript: as
// script, outside the panel shell's confirm dialog, so a confirmation
// message built from data could run in the page. Such a message gives way to
// the default one.
func TestConfirmationTextNeverRunsAsScript(t *testing.T) {
	for _, message := range []string{"js:alert(1)", "javascript:alert(1)", " JavaScript:alert(1)"} {
		for name, attrs := range map[string]map[string]any{
			"action": ActionAttributes("/do", true, message, "", "/admin"),
			"bulk":   BulkActionAttributes("/bulk", true, message, "", "/admin"),
		} {
			got, _ := attrs["hx-confirm"].(string)
			lower := strings.ToLower(strings.TrimSpace(got))
			if got == "" || strings.HasPrefix(lower, "js:") || strings.HasPrefix(lower, "javascript:") {
				t.Errorf("%s confirmation %q: hx-confirm %q; want the default message", name, message, got)
			}
		}
	}
	if got := ActionAttributes("/do", true, "Delete js:thing?", "", "/admin")["hx-confirm"]; got != "Delete js:thing?" {
		t.Errorf("a message that only contains js: became %q", got)
	}
}
