package fields_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func TestFormSelectDefaultValueFnSeedsSelectedOption(t *testing.T) {
	setup()

	definition := Form("name", getDriver()).Schema(
		FormSelect("Name").
			DefaultValueFn(func(ctx *ctxForm.Field[BasicModel]) string {
				return "1"
			}).
			OptionsUnordered(map[string]string{
				"1": "One",
				"2": "Two",
			}).
			DisabledOptionsFn(func(ctx *ctxForm.Field[BasicModel]) []string {
				return []string{"2"}
			}),
	)
	mux := http.NewServeMux()
	registerNewForm(mux, definition)

	request := httptest.NewRequest(http.MethodGet, "/create/form", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", response.Code)
	}

	document, err := goquery.NewDocumentFromReader(strings.NewReader(response.Body.String()))
	if err != nil {
		t.Fatalf("parse rendered form: %v", err)
	}
	rawConfig, exists := document.Find("#Name-container").Attr("data-select-config")
	if !exists {
		t.Fatal("expected the custom select configuration")
	}

	var config struct {
		Keys         []string `json:"keys"`
		Values       []string `json:"values"`
		DisabledKeys []string `json:"disabledKeys"`
	}
	if err := json.Unmarshal([]byte(rawConfig), &config); err != nil {
		t.Fatalf("parse custom select configuration: %v", err)
	}
	if !reflect.DeepEqual(config.Keys, []string{"1"}) {
		t.Fatalf("expected callback default key to be selected, got %#v", config.Keys)
	}
	if value, exists := document.Find("#Name").Attr("value"); !exists || value != "1" {
		t.Fatalf("expected hidden select input to render its initial key, got %q (exists=%t)", value, exists)
	}
	if !reflect.DeepEqual(config.Values, []string{"One"}) {
		t.Fatalf("expected callback default label to be selected, got %#v", config.Values)
	}
	if !reflect.DeepEqual(config.DisabledKeys, []string{"2"}) {
		t.Fatalf("expected callback disabled key in select configuration, got %#v", config.DisabledKeys)
	}
}
