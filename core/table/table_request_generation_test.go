package table

import (
	"net/http/httptest"
	"testing"
)

func TestEchoTableRequestGeneration(t *testing.T) {
	req := httptest.NewRequest("GET", "/events/table/row?request_generation=42", nil)
	recorder := httptest.NewRecorder()

	echoTableRequestGeneration(recorder, req)

	if got := recorder.Header().Get("X-Iridium-Table-Generation"); got != "42" {
		t.Fatalf("expected echoed generation 42, got %q", got)
	}
}

func TestEchoTableRequestGenerationRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{"", "0", "-1", "invalid", "9007199254740992"} {
		req := httptest.NewRequest("GET", "/events/table/row?request_generation="+value, nil)
		recorder := httptest.NewRecorder()
		echoTableRequestGeneration(recorder, req)
		if got := recorder.Header().Get("X-Iridium-Table-Generation"); got != "" {
			t.Fatalf("expected no header for %q, got %q", value, got)
		}
	}
}
