package form_test

import (
	"testing"
	"time"

	"github.com/goiridium/iridium/core/field/display"
)

type displayDateModel struct {
	ID      uint
	Founded time.Time
	Seen    time.Time
	Own     time.Time
	Never   *time.Time
}

// A display field's date had its month in English whatever the reader's
// language. It reads as that language writes a date now, in what a click
// copies too; a layout of the field's own is Go's.
func TestADisplayFieldsDateReadsInTheReadersLanguage(t *testing.T) {
	pinAppZone(t, "America/Toronto")
	afternoon := time.Date(2024, 2, 10, 20, 30, 0, 0, time.UTC)
	record := displayDateModel{ID: 1, Founded: time.Date(1834, 3, 6, 0, 0, 0, 0, time.UTC), Seen: afternoon, Own: afternoon}
	for locale, want := range map[string]map[string]string{
		"en": {"Founded": "6 Mar 1834", "Seen": "10 Feb 2024, 15:30"},
		"fr": {"Founded": "6 mars 1834", "Seen": "10 févr. 2024, 15:30"},
		"de": {"Founded": "6. März 1834", "Seen": "10. Feb. 2024, 15:30"},
		"ar": {"Founded": "٦ مارس ١٨٣٤", "Seen": "١٠ فبراير ٢٠٢٤، ١٥:٣٠"},
	} {
		doc := displayedRecord(t, locale, record,
			display.NewText[displayDateModel]("Founded").Date(),
			display.NewText[displayDateModel]("Seen").DateTime().Copyable(),
			display.NewText[displayDateModel]("Own").Date("Jan 2"),
			display.NewText[displayDateModel]("Never").Date().Placeholder("not yet"),
		)
		want["Own"], want["Never"] = "Feb 10", "not yet"
		for label, text := range want {
			if got := squash(displayValue(t, doc, label).Text()); got != text {
				t.Errorf("%s: %s shows %q, want %q", locale, label, got, text)
			}
		}
		if copied := displayValue(t, doc, "Seen").Find("[data-copy-value]").AttrOr("data-copy-value", ""); copied != want["Seen"] {
			t.Errorf("%s: a click copies %q, want the date as shown", locale, copied)
		}
	}
}
