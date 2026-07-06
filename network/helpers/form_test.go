package helpers

import (
	"net/http/httptest"
	"testing"
)

func TestGetFormDataProvidesWritableValuesForEmptyRequest(t *testing.T) {
	request := httptest.NewRequest("POST", "/forms", nil)

	data, err := GetFormData(request)
	if err != nil {
		t.Fatalf("get form data: %v", err)
	}

	data.Values.Set("Name", "Iridium")
	if got := data.Values.Get("Name"); got != "Iridium" {
		t.Fatalf("expected writable form values, got %q", got)
	}
}
