package bfield

import (
	"reflect"
	"testing"
	"time"
)

func TestTimeBlockWhitelistDatesConfig(t *testing.T) {
	block := NewTimeBlock()
	block.WhitelistDatesT = []time.Time{
		time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC),
		time.Time{},
		time.Date(2026, 7, 11, 0, 0, 0, 0, time.UTC),
	}

	got, ok := block.GetCustomConfig()["enable"].([]string)
	if !ok {
		t.Fatalf("expected enable config to be []string")
	}

	want := []string{"2026-07-09", "2026-07-11"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("enable config: got %v want %v", got, want)
	}
}

func TestTimeBlockUsesCustomPickerByDefault(t *testing.T) {
	block := NewTimeBlock()
	if got := block.GetCustomConfig()["disableMobile"]; got != true {
		t.Fatalf("disableMobile: got %v want true", got)
	}

	block.NativeMobileBool = true
	if _, ok := block.GetCustomConfig()["disableMobile"]; ok {
		t.Fatal("native mobile opt-in should not disable the browser picker")
	}
}

func TestTimeBlockCustomConfigStillUsesCustomPickerByDefault(t *testing.T) {
	block := NewTimeBlock()
	block.CustomConfigMap = map[string]any{"dateFormat": "H:i"}

	config := block.GetCustomConfig()
	if config["disableMobile"] != true {
		t.Fatalf("disableMobile: got %v want true", config["disableMobile"])
	}
	if _, ok := block.CustomConfigMap["disableMobile"]; ok {
		t.Fatal("GetCustomConfig should not mutate the caller's map")
	}
}

func TestTimeBlockCustomConfigHonoursDisplayFormat(t *testing.T) {
	block := NewTimeBlock()
	block.CustomConfigMap = map[string]any{
		"shorthandCurrentMonth": true,
	}
	block.DisplayFormatStr = "D, M j, Y"

	config := block.GetCustomConfig()
	if config["dateFormat"] != "D, M j, Y" {
		t.Fatalf("dateFormat: got %v want D, M j, Y", config["dateFormat"])
	}
	if config["shorthandCurrentMonth"] != true {
		t.Fatalf("custom option was lost: got %v", config["shorthandCurrentMonth"])
	}
}

func TestTimeBlockNativeMobileOverridesCustomConfig(t *testing.T) {
	block := NewTimeBlock()
	block.NativeMobileBool = true
	block.CustomConfigMap = map[string]any{"disableMobile": true}

	if _, ok := block.GetCustomConfig()["disableMobile"]; ok {
		t.Fatal("native mobile opt-in should take precedence over custom Flatpickr config")
	}
}

func TestTimeBlockHideCalendarEnablesTimeOnlyPicker(t *testing.T) {
	block := NewTimeBlock()
	block.HideCalendarBool = true
	block.MinuteIncrementInt = 15
	block.DefaultHourInt = 12

	config := block.GetCustomConfig()
	if config["enableTime"] != true {
		t.Fatalf("enableTime: got %v want true", config["enableTime"])
	}
	if config["noCalendar"] != true {
		t.Fatalf("noCalendar: got %v want true", config["noCalendar"])
	}
	if config["dateFormat"] != "H:i" {
		t.Fatalf("dateFormat: got %v want H:i", config["dateFormat"])
	}
}

func TestTimeBlockWeekNumbersUsesFlatpickrConfigKey(t *testing.T) {
	block := NewTimeBlock()
	block.WeekNumbersBool = true

	config := block.GetCustomConfig()
	if config["weekNumbers"] != true {
		t.Fatalf("weekNumbers: got %v want true", config["weekNumbers"])
	}
	if _, ok := config["showWeekNumbers"]; ok {
		t.Fatal("week number configuration must use Flatpickr's weekNumbers key")
	}
}

func TestTimeBlockHideCalendarEnablesTimeOnlyPicker(t *testing.T) {
	block := NewTimeBlock()
	block.HideCalendarBool = true
	block.MinuteIncrementInt = 15
	block.DefaultHourInt = 12

	config := block.GetCustomConfig()
	if config["enableTime"] != true {
		t.Fatalf("enableTime: got %v want true", config["enableTime"])
	}
	if config["noCalendar"] != true {
		t.Fatalf("noCalendar: got %v want true", config["noCalendar"])
	}
	if config["dateFormat"] != "H:i" {
		t.Fatalf("dateFormat: got %v want H:i", config["dateFormat"])
	}
}

func TestTimeBlockDisplayFormatOverridesCustomConfig(t *testing.T) {
	block := NewTimeBlock()
	block.CustomConfigMap = map[string]any{
		"shorthandCurrentMonth": true,
		"dateFormat":             "Y-m-d",
	}
	block.DisplayFormatStr = "D, M j, Y"

	config := block.GetCustomConfig()
	if config["mode"] != "single" {
		t.Fatalf("mode: got %v want single", config["mode"])
	}
	if config["shorthandCurrentMonth"] != true {
		t.Fatalf("custom option was lost: %#v", config)
	}
	if config["dateFormat"] != "D, M j, Y" {
		t.Fatalf("dateFormat: got %v want explicit display format", config["dateFormat"])
	}
}
