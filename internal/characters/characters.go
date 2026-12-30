// Package characters finds the characters of a text as a reader sees them.
package characters

import "unicode"

// First returns the first character of text, and "" where there is none. A
// character is what a reader sees as one: a letter with its accents, an emoji
// with its skin tone or the emoji joined to it, a flag, a Korean syllable
// written in parts.
func First(text string) string {
	var prev rune
	indicators := 0 // regional indicators in a row, up to prev
	for i, r := range text {
		if i > 0 && !joins(prev, r, indicators) {
			return text[:i]
		}
		if isRegionalIndicator(r) {
			indicators++
		} else {
			indicators = 0
		}
		prev = r
	}
	return text
}

// joins reports whether next belongs to the same character as prev, after
// the extended grapheme clusters of Unicode's text segmentation (UAX #29),
// apart from its rarest rules.
func joins(prev, next rune, indicators int) bool {
	switch {
	case prev == '\r':
		return next == '\n'
	case isControl(prev) || isControl(next):
		return false
	case extends(next) || IsPrepend(prev):
		return true
	case prev == zeroWidthJoiner:
		// Joined emoji, such as a family or the rainbow flag.
		return unicode.Is(unicode.So, next) || next >= 0x1F000 && next <= 0x1FAFF
	case isRegionalIndicator(prev) && isRegionalIndicator(next):
		// A flag is a pair of them.
		return indicators%2 == 1
	case isLinker(prev):
		// A consonant cluster in an Indic script, joined by a virama.
		return unicode.IsLetter(next) && next>>7 == prev>>7
	}
	p, q := hangul(prev), hangul(next)
	return p == 'L' && (q == 'L' || q == 'V' || q == 'v' || q == 't') ||
		(p == 'v' || p == 'V') && (q == 'V' || q == 'T') ||
		(p == 't' || p == 'T') && q == 'T'
}

const zeroWidthJoiner = 0x200D

// extends reports whether r adds to the character before it: an accent or
// other mark, a variation selector, a skin tone, a joiner, a tag.
func extends(r rune) bool {
	return unicode.In(r, unicode.Mn, unicode.Me, unicode.Mc) ||
		r == 0x200C || r == zeroWidthJoiner ||
		r >= 0x1F3FB && r <= 0x1F3FF ||
		r >= 0xE0020 && r <= 0xE007F ||
		r == 0x0E33 || r == 0x0EB3
}

// isControl reports whether r stands alone: a control character, a line or
// paragraph separator, or an invisible format character such as a zero-width
// space or a direction mark.
func isControl(r rune) bool {
	if unicode.In(r, unicode.Cc, unicode.Zl, unicode.Zp) {
		return true
	}
	return unicode.Is(unicode.Cf, r) && r != 0x200C && r != zeroWidthJoiner &&
		!(r >= 0xE0020 && r <= 0xE007F) && !IsPrepend(r)
}

// IsPrepend reports whether r joins the character after it, as the Arabic
// number sign does the number it marks.
func IsPrepend(r rune) bool {
	switch {
	case r >= 0x0600 && r <= 0x0605, r == 0x06DD, r == 0x070F, r == 0x0890, r == 0x0891, r == 0x08E2,
		r == 0x110BD, r == 0x110CD:
		return true
	}
	return false
}

func isRegionalIndicator(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

// isLinker reports whether r is the virama of Devanagari, Bengali, Gujarati,
// Oriya, Telugu or Malayalam, which joins the consonants around it.
func isLinker(r rune) bool {
	switch r {
	case 0x094D, 0x09CD, 0x0ACD, 0x0B4D, 0x0C4D, 0x0D4D:
		return true
	}
	return false
}

// hangul returns the part of a Korean syllable r is: a leading consonant (L),
// a vowel (V), a trailing consonant (T), a whole syllable without a trailing
// consonant (v) or with one (t), and 0 for anything else.
func hangul(r rune) byte {
	switch {
	case r >= 0x1100 && r <= 0x115F, r >= 0xA960 && r <= 0xA97C:
		return 'L'
	case r >= 0x1160 && r <= 0x11A7, r >= 0xD7B0 && r <= 0xD7C6:
		return 'V'
	case r >= 0x11A8 && r <= 0x11FF, r >= 0xD7CB && r <= 0xD7FB:
		return 'T'
	case r >= 0xAC00 && r <= 0xD7A3:
		if (r-0xAC00)%28 == 0 {
			return 'v'
		}
		return 't'
	}
	return 0
}
