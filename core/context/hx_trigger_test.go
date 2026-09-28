package context

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// HX-Trigger can hold several events. Adding one must keep the others, also
// when an earlier one was written as a bare event name.
func TestAppendHXTriggerKeepsBareEvents(t *testing.T) {
	recorder := httptest.NewRecorder()
	recorder.Header().Set("HX-Trigger", "refresh-table, iridium-nav-refresh")
	ctx := NewContext(httptest.NewRequest(http.MethodPost, "/", nil), recorder)
	ctx.AppendHXTrigger("notify", map[string]string{"message": "Saved"})

	var triggers map[string]any
	if err := json.Unmarshal([]byte(recorder.Header().Get("HX-Trigger")), &triggers); err != nil {
		t.Fatalf("HX-Trigger is not JSON: %q", recorder.Header().Get("HX-Trigger"))
	}
	for _, name := range []string{"refresh-table", "iridium-nav-refresh", "notify"} {
		if _, ok := triggers[name]; !ok {
			t.Errorf("HX-Trigger lost %q: %v", name, triggers)
		}
	}
}
