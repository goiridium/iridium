package format

import (
	"slices"
	"strings"
	"unicode"

	"github.com/goiridium/iridium/internal/characters"
)

// IsBlank reports whether value shows nothing: it is empty, or all white space
// and characters that draw nothing, such as a no-break or zero-width space, a
// joiner or a direction mark.
func IsBlank(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool { return !isInvisible(r) }) < 0
}

func isInvisible(r rune) bool {
	return unicode.IsSpace(r) || !characters.IsPrepend(r) &&
		unicode.In(r, unicode.Cc, unicode.Cf, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// Limit cuts value to at most n characters, the last of them an ellipsis,
// and reports whether it cut anything. A cut never splits a character, which
// would show a different one.
func Limit(value string, n int) (string, bool) {
	if n <= 0 {
		return value, false
	}
	// keep is where the nth character starts: the n-1 before it are kept.
	keep, end := 0, 0
	for count := 0; count < n && end < len(value); count++ {
		if count == n-1 {
			keep = end
		}
		end += len(characters.First(value[end:]))
	}
	if end == len(value) {
		return value, false
	}
	return closeBidi(strings.TrimRight(value[:keep], " ")) + "…", true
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
