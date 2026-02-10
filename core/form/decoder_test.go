package form_test

import (
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/form"
)

type TestStruct struct {
	Id        uint
	Name      string
	Age       int
	BirthDate time.Time
}

func (t TestStruct) GetId() uint { return t.Id }

func TestParseFormToGorilla(t *testing.T) {
	t.Run("strips prefixes separated by ::", func(t *testing.T) {
		input := url.Values{
			"user::first_name":  []string{"John"},
			"user::last_name":   []string{"Doe"},
			"user::middle-name": []string{"Smith"},
			"user::middle.name": []string{"Harry"},
			"age":               []string{"30"},
			"meta::data::id":    []string{"123"},
			"tags[]":            []string{"go", "htmx"},
			"whatever::tags[1]": []string{"htmx"},
		}

		expected := url.Values{
			"first_name":  []string{"John"},
			"last_name":   []string{"Doe"},
			"middle-name": []string{"Smith"},
			"middle.name": []string{"Harry"},
			"age":         []string{"30"},
			"id":          []string{"123"},
			"tags[]":      []string{"go", "htmx"},
			"tags[1]":     []string{"htmx"},
		}

		result := form.ParseFormToGorilla(input)

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("Expected %v, got %v", expected, result)
		}
	})
}

func TestFormValuesToType(t *testing.T) {
	t.Run("decodes basic values and custom time format", func(t *testing.T) {
		input := url.Values{
			"Name":      []string{"Alice"},
			"Age":       []string{"25"},
			"BirthDate": []string{"2023-10-25T00:00:00.000"},
		}

		result, err := form.FormValuesToType[TestStruct](input)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		expectedDate, _ := time.ParseInLocation("2006-01-02", "2023-10-25", config.Config.TimeZone)

		expected := &TestStruct{
			Name:      "Alice",
			Age:       25,
			BirthDate: expectedDate,
		}

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("Expected %+v, got %+v", expected, result)
		}
	})

	t.Run("handles empty time string gracefully", func(t *testing.T) {
		input := url.Values{
			"Name":      []string{"Bob"},
			"BirthDate": []string{""}, // Should be zero time
		}

		result, err := form.FormValuesToType[TestStruct](input)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if !result.BirthDate.IsZero() {
			t.Error("Expected zero time for empty date string")
		}
	})
}

func TestParseTypeToValues(t *testing.T) {
	t.Run("encodes struct to url values", func(t *testing.T) {
		input := &TestStruct{
			Name: "Charlie",
			Age:  40,
		}

		values, err := form.ParseTypeToValues(input)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if values.Get("Name") != "Charlie" {
			t.Errorf("Expected name Charlie, got %s", values.Get("name"))
		}
		if values.Get("Age") != "40" {
			t.Errorf("Expected age 40, got %s", values.Get("age"))
		}
	})
}
