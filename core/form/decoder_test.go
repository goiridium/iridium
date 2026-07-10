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

func (t TestStruct) GetID() uint { return t.Id }

// ParseFormToGorilla was removed in the dual-path refactor - form data
// arrives already gorilla-shaped because the HTML form name IS the
// field's data path. The dedicated translation step is no longer
// needed (see core/field/base_field_resolvable.go for the rationale).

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

	t.Run("decodes timezone-aware RFC3339 values", func(t *testing.T) {
		result, err := form.FormValuesToType[TestStruct](url.Values{
			"BirthDate": {"2026-07-01T10:30:00-04:00"},
		})
		if err != nil {
			t.Fatal(err)
		}
		expected := time.Date(2026, time.July, 1, 14, 30, 0, 0, time.UTC)
		if !result.BirthDate.Equal(expected) {
			t.Fatalf("expected %v, got %v", expected, result.BirthDate)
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

	t.Run("preserves year-zero time-only clock values", func(t *testing.T) {
		originalLocation := config.Config.TimeZone
		config.Config.TimeZone, _ = time.LoadLocation("America/Toronto")
		t.Cleanup(func() { config.Config.TimeZone = originalLocation })

		input := &TestStruct{
			BirthDate: time.Date(0, time.January, 1, 0, 1, 12, 0, time.UTC),
		}
		values, err := form.ParseTypeToValues(input)
		if err != nil {
			t.Fatal(err)
		}
		if got := values.Get("BirthDate"); got != "0000-01-01T00:01:12.000" {
			t.Fatalf("expected the time-only clock to remain unchanged, got %q", got)
		}
	})
}
