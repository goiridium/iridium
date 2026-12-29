package format

import (
	"slices"
	"strings"
	"unicode"
)

// IsBlank reports whether value shows nothing: it is empty, or all white space
// and characters that draw nothing, such as a no-break or zero-width space, a
// joiner or a direction mark.
func IsBlank(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool { return !isInvisible(r) }) < 0
}

func isInvisible(r rune) bool {
	return unicode.IsSpace(r) || !isPrepend(r) &&
		unicode.In(r, unicode.Cc, unicode.Cf, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// Limit cuts value to at most n characters, the last of them an ellipsis,
// and reports whether it cut anything. A character is what a reader sees as
// one: a letter with its accents, an emoji with its skin tone or the emoji
// joined to it, a flag, a Korean syllable written in parts. A cut never
// splits one, which would show a different character.
func Limit(value string, n int) (string, bool) {
	if n <= 0 {
		return value, false
	}
	// keep is where the nth character starts: the n-1 before it are kept.
	keep, count := 0, 0
	var prev rune
	indicators := 0 // regional indicators in a row, up to prev
	for i, r := range value {
		if i > 0 && !joins(prev, r, indicators) {
			count++
			if count == n-1 {
				keep = i
			}
			if count == n {
				return closeBidi(strings.TrimRight(value[:keep], " ")) + "…", true
			}
		}
		if isRegionalIndicator(r) {
			indicators++
		} else {
			indicators = 0
		}
		prev = r
	}
	return value, false
}

// Affix returns value with prefix before it and suffix after it.
func Affix(prefix, value, suffix string) string {
	if suffix != "" {
		value = closeBidi(value)
	}
	return prefix + value + suffix
}

// closeBidi ends the directional overrides, embeddings and isolates that value
// starts and leaves open, which would reorder the text put after it.
func closeBidi(value string) string {
	const endEmbedding, endIsolate = '\u202C', '\u2069'
	var ends []rune // what ends each one open, the innermost last
	for _, r := range value {
		switch r {
		case '\u202A', '\u202B', '\u202D', '\u202E':
			ends = append(ends, endEmbedding)
		case '\u2066', '\u2067', '\u2068':
			ends = append(ends, endIsolate)
		case endEmbedding:
			// It can't end one that an isolate was opened in.
			if last := len(ends) - 1; last >= 0 && ends[last] == endEmbedding {
				ends = ends[:last]
			}
		case endIsolate:
			// It ends the embeddings opened in its isolate too.
			for i := len(ends) - 1; i >= 0; i-- {
				if ends[i] == endIsolate {
					ends = ends[:i]
					break
				}
			}
		}
	}
	slices.Reverse(ends)
	return value + string(ends)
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
	case extends(next) || isPrepend(prev):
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
		!(r >= 0xE0020 && r <= 0xE007F) && !isPrepend(r)
}

// isPrepend reports whether r joins the character after it, as the Arabic
// number sign does the number it marks.
func isPrepend(r rune) bool {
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
