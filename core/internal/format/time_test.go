package format

import (
	"context"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/i18n/translations"
)

// readerIn is the context of a reader of locale in an app in Toronto.
func readerIn(t *testing.T, locale string) context.Context {
	t.Helper()
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Skip(err)
	}
	ctx := config.NewContext(context.Background(), &config.IridiumConfig{TimeZone: toronto})
	return context.WithValue(ctx, ctxkeys.Locale, locale)
}

func TestDateTextTakesALayout(t *testing.T) {
	cases := []struct{ value, layout, want string }{
		// Form state's wall-clock time is already in the app's zone.
		{"2024-03-05T09:30:00.000", "2 Jan 2006 15:04", "5 Mar 2024 09:30"},
		// RFC 3339 is moved into it.
		{"2024-03-05T14:30:00Z", "2 Jan 2006 15:04", "5 Mar 2024 09:30"},
		{"2024-03-05", "2 Jan 2006", "5 Mar 2024"},
		{"0001-01-01T00:00:00.000", "2 Jan 2006", "0001-01-01T00:00:00.000"},
		{"soon", "2 Jan 2006", "soon"},
	}
	for _, c := range cases {
		if got := AsDateTime([]string{c.layout}).DateText(readerIn(t, "en"), c.value); got != c.want {
			t.Errorf("%q with layout %q reads %q, want %q", c.value, c.layout, got, c.want)
		}
	}
}

// Iridium stores a date without a time at midnight UTC, and form state holds
// it as wall-clock time in the app's zone: the evening before, in a zone
// behind UTC.
func TestDateTextShowsAStoredDateOnItsDay(t *testing.T) {
	cases := []struct{ locale, value, want string }{
		{"en", "1975-09-19T20:00:00.000", "20 Sep 1975"},
		{"fr", "1975-09-19T20:00:00.000", "20 sept. 1975"},
		// Any other time is on its date in the app's zone.
		{"en", "1975-09-19T21:30:00.000", "19 Sep 1975"},
		{"ja", "1975-09-19T21:30:00.000", "1975年9月19日"},
	}
	for _, c := range cases {
		if got := AsDate(nil).DateText(readerIn(t, c.locale), c.value); got != c.want {
			t.Errorf("%s in %s reads %q, want %q", c.value, c.locale, got, c.want)
		}
	}
}

// A date column read "10 Feb 2024" in every language, since Go's time package
// has English month names only. In Arabic its digits also differed from the
// numbers beside it.
func TestADateReadsAsItsReadersLanguageWritesIt(t *testing.T) {
	for locale, want := range map[string]struct{ date, dateTime string }{
		"en":    {"10 Feb 2024", "10 Feb 2024, 09:05"},
		"fr":    {"10 févr. 2024", "10 févr. 2024, 09:05"},
		"de":    {"10. Feb. 2024", "10. Feb. 2024, 09:05"},
		"es":    {"10 feb 2024", "10 feb 2024, 09:05"},
		"pt":    {"10 de fev. de 2024", "10 de fev. de 2024, 09:05"},
		"pt-br": {"10 de fev. de 2024", "10 de fev. de 2024, 09:05"},
		"ja":    {"2024年2月10日", "2024年2月10日 09:05"},
		"zh":    {"2024年2月10日", "2024年2月10日 09:05"},
		"zh-tw": {"2024年2月10日", "2024年2月10日 09:05"},
		"ko":    {"2024년 2월 10일", "2024년 2월 10일 09:05"},
		"ar":    {"١٠ فبراير ٢٠٢٤", "١٠ فبراير ٢٠٢٤، ٠٩:٠٥"},
	} {
		ctx := readerIn(t, locale)
		const value = "2024-02-10T09:05:00.000"
		if got := AsDate(nil).DateText(ctx, value); got != want.date {
			t.Errorf("a date in %s reads %q, want %q", locale, got, want.date)
		}
		if got := AsDateTime(nil).DateText(ctx, value); got != want.dateTime {
			t.Errorf("a date and time in %s reads %q, want %q", locale, got, want.dateTime)
		}
		if got := AsDate([]string{"January 2, 2006"}).DateText(ctx, value); got != "February 10, 2024" {
			t.Errorf("the app's own layout reads %q in %s, want it as Go writes it", got, locale)
		}
	}
}

// Every shipped catalogue names the twelve months, long and short, and lays a
// date out so that no English is left in it.
func TestEveryLanguageNamesItsMonths(t *testing.T) {
	for locale, catalogue := range map[string]map[string]string{
		"en": translations.En, "fr": translations.Fr, "de": translations.De, "es": translations.Es, "pt": translations.Pt,
		"ja": translations.Ja, "zh": translations.Zh, "ko": translations.Ko, "ar": translations.Ar,
	} {
		for _, key := range []string{"format.months", "format.months_short"} {
			names := strings.Split(catalogue[key], "|")
			seen := map[string]bool{}
			for _, name := range names {
				seen[name] = name != ""
			}
			if len(names) != 12 || len(seen) != 12 || seen[""] {
				t.Errorf("%s in %s has %d names (%d different), want the twelve months: %q", key, locale, len(names), len(seen), names)
			}
		}
		if locale == "en" {
			continue
		}
		ctx := readerIn(t, locale)
		for month := time.January; month <= time.December; month++ {
			value := time.Date(2024, month, 10, 9, 5, 0, 0, time.UTC).Format("2006-01-02T15:04:05.000")
			got := AsDateTime(nil).DateText(ctx, value)
			// A name another language spells as English does ("Mai" isn't one)
			// is its own catalogue's.
			english := month.String()[:3]
			if own := strings.Split(catalogue["format.months_short"], "|")[month-1]; strings.Contains(got, english) && !strings.Contains(own, english) {
				t.Errorf("%s in %s still has the English month: %q", month, locale, got)
			}
		}
	}
}

// An app's catalogue may set the layouts and names, and one that sets some of
// them gets the others from its language, then from the fallback language.
func TestDatesFollowTheAppsCatalogue(t *testing.T) {
	was := i18n.GlobalTranslator
	t.Cleanup(func() { i18n.SetTranslator(was) })
	withoutDates := maps.Clone(translations.Fr)
	for _, key := range []string{"format.date", "format.date_time", "format.months", "format.months_short"} {
		delete(withoutDates, key)
	}
	i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{
		"en":    translations.En,
		"fr":    translations.Fr,
		"fr-CA": {"format.date": "Le 2 January 2006"},
		"it":    {"ui.actions.cancel": "Annulla"},
		"nl":    {"format.months_short": "jan|feb|mrt|apr|mei|jun|jul|aug|sep|okt|nov|dec"},
	}))
	const value = "2024-03-10T09:05:00.000"
	for locale, want := range map[string]string{
		"fr-ca": "Le 10 mars 2024",
		"it":    "10 Mar 2024",
		"nl":    "10 mrt 2024",
	} {
		if got := AsDate(nil).DateText(readerIn(t, locale), value); got != want {
			t.Errorf("a date in %s reads %q, want %q", locale, got, want)
		}
	}
	// A catalogue made before these keys existed.
	i18n.SetTranslator(i18n.NewTranslator("fr", "fr", i18n.Catalog{"fr": withoutDates}))
	if got := AsDateTime(nil).DateText(readerIn(t, "fr"), value); got != "10 Mar 2024, 09:05" {
		t.Errorf("a catalogue with no date keys reads %q, want the English layout", got)
	}
}
