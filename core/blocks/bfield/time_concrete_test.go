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
