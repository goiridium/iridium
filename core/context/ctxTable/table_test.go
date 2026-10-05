package ctxTable

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context"
)

type refreshRow struct{ ID uint }

// A table header action that notifies the user and refreshes the table sends
// both events; RefreshTable used to overwrite HX-Trigger with its own name.
func TestRefreshTableKeepsTheOtherTriggers(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx := &Table[refreshRow]{Context: context.NewContext(httptest.NewRequest("POST", "/", nil), recorder)}
	ctx.AppendHXTrigger("notify", map[string]string{"message": "Exported"})
	ctx.RefreshTable()

	var triggers map[string]any
	if err := json.Unmarshal([]byte(recorder.Header().Get("HX-Trigger")), &triggers); err != nil {
		t.Fatalf("HX-Trigger is not JSON: %q", recorder.Header().Get("HX-Trigger"))
	}
	for _, name := range []string{"notify", "refresh-table"} {
		if _, ok := triggers[name]; !ok {
			t.Errorf("HX-Trigger lost %q: %v", name, triggers)
		}
	}
}
