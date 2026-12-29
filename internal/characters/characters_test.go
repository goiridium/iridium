package characters

import "testing"

func TestFirstIsAWholeCharacter(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"nothing", "", ""},
		{"a letter", "Toronto", "T"},
		{"an accent written apart", "E\u0301mile", "E\u0301"},
		{"a skin tone", "👩🏽 Sam", "👩🏽"},
		{"joined emoji", "👩🏽\u200D🔬👨", "👩🏽\u200D🔬"},
		{"one flag of two", "🇨🇦🇧🇷", "🇨🇦"},
		{"half a flag", "🇨a", "🇨"},
		{"a Korean syllable in parts", "\u1112\u1161\u11AB\u1100", "\u1112\u1161\u11AB"},
		{"a line break", "\r\na", "\r\n"},
		{"bytes that aren't text", "\xffa", "\xff"},
	} {
		if got := First(c.text); got != c.want {
			t.Errorf("%s: First(%q) = %q, want %q", c.name, c.text, got, c.want)
		}
	}
}
