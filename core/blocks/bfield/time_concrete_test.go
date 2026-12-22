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
}

// The box of a picker with a time showed 14:30 beside a clock that said
// 02:30 PM. It shows what the clock does; what a table filter sends keeps the
// 24-hour clock.
func TestATimePickersBoxShowsTheClockItsPickerDoes(t *testing.T) {
	for name, test := range map[string]struct {
		configure   func(*TimeBlock)
		shown, sent any
	}{
		"a time":                   {func(b *TimeBlock) { b.HideCalendarBool = true }, "h:i K", "H:i"},
		"a time with seconds":      {func(b *TimeBlock) { b.HideCalendarBool, b.HasSecondsBool = true, true }, "h:i:S K", "H:i:S"},
		"a date and time":          {func(b *TimeBlock) { b.HasTimeBool = true }, "Y-m-d h:i K", "Y-m-d H:i"},
		"its seconds":              {func(b *TimeBlock) { b.HasTimeBool, b.HasSecondsBool = true, true }, "Y-m-d h:i:S K", "Y-m-d H:i:S"},
		"a 24-hour time":           {func(b *TimeBlock) { b.HideCalendarBool, b.Time24HrBool = true, true }, "H:i", nil},
		"a date and 24-hour time":  {func(b *TimeBlock) { b.HasTimeBool, b.Time24HrBool = true, true }, "Y-m-d H:i", nil},
		"a 24-hour clock set raw":  {func(b *TimeBlock) { b.HideCalendarBool, b.CustomConfigMap = true, map[string]any{"time_24hr": true} }, "H:i", nil},
		"a format of the app's":    {func(b *TimeBlock) { b.HideCalendarBool, b.DisplayFormatStr = true, "H\\h i" }, "H\\h i", nil},
		"a format of its own, raw": {func(b *TimeBlock) { b.HasTimeBool, b.CustomConfigMap = true, map[string]any{"dateFormat": "d/m/Y H:i"} }, "d/m/Y H:i", nil},
		"a date":                   {func(*TimeBlock) {}, nil, nil},
	} {
		block := NewTimeBlock()
		test.configure(block)
		config := block.GetCustomConfig()
		if config["dateFormat"] != test.shown || config["valueFormat"] != test.sent {
			t.Errorf("%s: shows %v and sends %v, want %v and %v", name, config["dateFormat"], config["valueFormat"], test.shown, test.sent)
		}
	}
}

func TestTimeBlockDisplayFormatOverridesCustomConfig(t *testing.T) {
	block := NewTimeBlock()
	block.CustomConfigMap = map[string]any{
		"shorthandCurrentMonth": true,
		"dateFormat":            "Y-m-d",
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
