package format

import (
	"testing"
	"time"
)

func TestMoney(t *testing.T) {
	cases := []struct{ value, code, locale, want string }{
		{"1234.5", "USD", "en", "$1,234.50"},
		{"-5", "USD", "en", "-$5.00"},
		{"1234.5", "EUR", "de", "€1.234,50"},
		{"1234", "JPY", "ja", "￥1,234"},
		{"64.5", "CAD", "en", "CA$64.50"},
		{"64.5", "CAD", "en-CA", "$64.50"},
		{"1234.5", "CHF", "en", "CHF 1,234.50"},
		{"N/A", "USD", "en", "N/A"},
		{"12", "NOPE", "en", "12"},
		{"", "USD", "en", ""},
	}
	for _, c := range cases {
		if got := Money(c.value, c.code, c.locale); got != c.want {
			t.Errorf("Money(%q, %q, %q) = %q, want %q", c.value, c.code, c.locale, got, c.want)
		}
	}
}

func TestTime(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Skip(err)
	}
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
		if got := Time(c.value, c.layout, toronto); got != c.want {
			t.Errorf("Time(%q, %q) = %q, want %q", c.value, c.layout, got, c.want)
		}
	}
}

func TestLimit(t *testing.T) {
	if got, cut := Limit("Toronto", 10); got != "Toronto" || cut {
		t.Errorf("Limit under the length = %q, %t", got, cut)
	}
	if got, cut := Limit("Hello world again", 7); got != "Hello…" || !cut {
		t.Errorf("Limit = %q, %t, want Hello…", got, cut)
	}
	if got, _ := Limit("Ünïcödé", 4); got != "Ünï…" {
		t.Errorf("Limit counts characters, not bytes: %q", got)
	}
}

// A character can take several code points: an accent written apart from its
// letter, a skin tone, emoji joined into one, a flag's two letters, a Korean
// syllable in its parts. Limit counts and cuts whole characters; cutting by
// code point showed a different one, or a stray accent or letter.
func TestLimitKeepsCharactersWhole(t *testing.T) {
	for _, c := range []struct {
		name, value string
		n           int
		want        string
	}{
		{"an accent written apart", "Cafe\u0301 Cre\u0300me", 5, "Cafe\u0301…"},
		{"a skin tone", "👍🏽👍🏿👋🏻 hi", 2, "👍🏽…"},
		{"joined emoji", "👩\u200D👩\u200D👧\u200D👦 family", 3, "👩\u200D👩\u200D👧\u200D👦…"},
		{"the rainbow flag", "🏳\uFE0F\u200D🌈🏳\uFE0F\u200D⚧\uFE0F flags", 3, "🏳\uFE0F\u200D🌈🏳\uFE0F\u200D⚧\uFE0F…"},
		{"flags", "🇨🇦🇧🇷🇯🇵🇩🇪", 2, "🇨🇦…"},
		{"flags after a letter", "a🇨🇦🇧🇷🇯🇵", 3, "a🇨🇦…"},
		{"Korean syllables in parts", "\u1112\u1161\u11AB\u1100\u1173\u11AF \u1112\u1161\u11AB", 2, "\u1112\u1161\u11AB…"},
		{"a Devanagari consonant cluster", "नमस्ते दुनिया", 4, "नमस्ते…"},
		{"a Thai vowel mark", "สวัสดีครับ", 3, "สวั…"},
		{"many marks on one letter", "Z\u0336\u0321\u031B\u0324algo", 3, "Z\u0336\u0321\u031B\u0324a…"},
	} {
		if got, cut := Limit(c.value, c.n); got != c.want || !cut {
			t.Errorf("%s: Limit(%d) = %q, %t; want %q", c.name, c.n, got, cut, c.want)
		}
	}
	// A value of n characters is whole, however many code points they take.
	if got, cut := Limit("👩\u200D👩\u200D👧\u200D👦🇨🇦", 2); cut {
		t.Errorf("two characters cut to fit two: %q", got)
	}
}

// A date is stored at midnight UTC; form state holds it as wall-clock time in
// the app's zone, the evening before in Toronto. Date shows the stored date.
func TestDateShowsAStoredDateOnItsDay(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Skip(err)
	}
	if got := Date("1975-09-19T20:00:00.000", "2 Jan 2006", toronto); got != "20 Sep 1975" {
		t.Errorf("a date stored at midnight UTC shows as %q, want 20 Sep 1975", got)
	}
	// Any other time is on its date in the app's zone.
	if got := Date("1975-09-19T21:30:00.000", "2 Jan 2006", toronto); got != "19 Sep 1975" {
		t.Errorf("an evening time shows as %q, want 19 Sep 1975", got)
	}
}

// Imported data holds values that show nothing: spaces, a no-break or a
// zero-width space, a direction mark. IsBlank finds them, and no value with a
// character to see.
func TestIsBlank(t *testing.T) {
	for _, blank := range []string{
		"", " ", "\t\r\n", "\u00A0", "\u3000", "\u200B", "\uFEFF", "\u200E\u200F", "\u200D", "\u00AD", "\u2060 \u202E", "\u3164", "\uFE0F", "\x00",
	} {
		if !IsBlank(blank) {
			t.Errorf("IsBlank(%+q) = false", blank)
		}
	}
	for _, shown := range []string{"0", "-", " a ", "\u200B.", "\u0301", "\u0600", "\uFFFD", "\xff", "👩\u200D👧"} {
		if IsBlank(shown) {
			t.Errorf("IsBlank(%+q) = true", shown)
		}
	}
}

// A right-to-left override in a value ends with it. Left open, it would turn
// around the text put after the value too: with "[" and "] CAD" around it,
// "\u202egnp.exe" would read "[DAC [exe.png".
func TestAnOverrideEndsWithItsValue(t *testing.T) {
	const override, embedding, isolate, endEmbedding, endIsolate = "\u202e", "\u202b", "\u2066", "\u202c", "\u2069"
	cut, _ := Limit(override+"gnp.exe", 4)
	for _, c := range []struct{ got, want string }{
		{Affix("[", override+"gnp.exe", "] CAD"), "[" + override + "gnp.exe" + endEmbedding + "] CAD"},
		{cut, override + "gn" + endEmbedding + "…"},
		{JoinList([]string{override + "a", "b"}), override + "a" + endEmbedding + ", b"},
		{Affix("", embedding+isolate+"a", "!"), embedding + isolate + "a" + endIsolate + endEmbedding + "!"},
		// Nothing comes after the value.
		{Affix("[", override+"gnp.exe", ""), "[" + override + "gnp.exe"},
		// What the value ends itself isn't ended again.
		{Affix("", override+"a"+endEmbedding+"b", "!"), override + "a" + endEmbedding + "b!"},
		{Affix("", isolate+override+"a"+endIsolate, "!"), isolate + override + "a" + endIsolate + "!"},
		{Affix("", "a"+endEmbedding+endIsolate, "!"), "a" + endEmbedding + endIsolate + "!"},
	} {
		if c.got != c.want {
			t.Errorf("got %+q, want %+q", c.got, c.want)
		}
	}
}
