package ctxTable

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context"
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

// A bulk action's context had no RefreshTable, unlike a header or row
// action's, so a bulk action that changed rows couldn't ask for a refresh
// without building the trigger itself.
func TestABulkActionCanRefreshTheTable(t *testing.T) {
	recorder := httptest.NewRecorder()
	var ctx interface{ RefreshTable() } = &TableBulkAction[refreshRow]{Context: context.NewContext(httptest.NewRequest("POST", "/", nil), recorder)}
	ctx.RefreshTable()
	var triggers map[string]any
	if err := json.Unmarshal([]byte(recorder.Header().Get("HX-Trigger")), &triggers); err != nil {
		t.Fatalf("HX-Trigger is not JSON: %q", recorder.Header().Get("HX-Trigger"))
	}
	if _, ok := triggers["refresh-table"]; !ok {
		t.Errorf("HX-Trigger has no refresh-table: %v", triggers)
	}
}
