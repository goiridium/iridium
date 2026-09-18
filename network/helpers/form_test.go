package helpers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/formstate"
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

func TestGetFormDataSeparatesCheckpointAndSubmissionMeta(t *testing.T) {
	values := url.Values{
		"Name":         {"Iridium"},
		StateFieldName: {"sealed-token"},
		MetaFieldName:  {`{"version":1,"touched":["Name"],"commands":[]}`},
		"_touched":     {"old"},
	}
	request := httptest.NewRequest(http.MethodPost, "/forms", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	data, err := GetFormData(request)
	if err != nil {
		t.Fatalf("get form data: %v", err)
	}
	if !data.HasState || data.StateToken != "sealed-token" {
		t.Fatalf("checkpoint was not separated: %+v", data)
	}
	if !data.HasMeta || len(data.Meta.Touched) != 1 || data.Meta.Touched[0] != "Name" {
		t.Fatalf("submission metadata was not separated: %+v", data)
	}
	if len(data.Meta.Touched) != 1 || data.Meta.Touched[0] == "old" {
		t.Fatal("legacy _touched transport must not be authoritative")
	}
	if _, ok := data.Values[StateFieldName]; ok {
		t.Fatal("checkpoint leaked into model-facing values")
	}
	if _, ok := data.Values[MetaFieldName]; ok {
		t.Fatal("submission metadata leaked into model-facing values")
	}
	if got := data.Values.Get("Name"); got != "Iridium" {
		t.Fatalf("visible value changed while parsing transport: %q", got)
	}
}

func TestGetFormDataRejectsObsoleteDeltaProtocol(t *testing.T) {
	values := url.Values{"_iridium_delta": {`{"version":1}`}}
	request := httptest.NewRequest(http.MethodPost, "/forms", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if _, err := GetFormData(request); err == nil {
		t.Fatal("obsolete delta protocol was accepted")
	}
}

func TestGetFormDataRejectsDuplicateCheckpoint(t *testing.T) {
	values := url.Values{StateFieldName: {"one", "two"}}
	request := httptest.NewRequest(http.MethodPost, "/forms", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if _, err := GetFormData(request); err == nil {
		t.Fatal("expected duplicate checkpoint to be rejected")
	} else {
		var failure *formstate.Failure
		if !errors.As(err, &failure) || failure.HTTPStatus() != http.StatusBadRequest {
			t.Fatalf("duplicate checkpoint returned an unsafe error: %v", err)
		}
	}
}
