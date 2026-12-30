// Package words writes the names in Go code as the words a person reads.
package words

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// mixedCase are initialisms and names with a capital or a small letter
// inside, which the case of their letters alone would break apart.
var mixedCase = []string{
	"OAuth", "IPv4", "IPv6",
	"GitHub", "GitLab", "LinkedIn", "PayPal", "TikTok", "WhatsApp", "YouTube",
}

// Split returns the words of a Go name as they are written there. A word
// starts at a capital or a digit, and a run of them is one word, an
// initialism, plural or not: "HTMLBody" is "HTML" and "Body", "UserIDs"
// "User" and "IDs", "Address2" "Address" and "2". Underscores separate words
// too.
func Split(name string) []string {
	var words []string
	for part := range strings.SplitSeq(name, "_") {
		letters := []rune(part)
		for len(letters) > 0 {
			end := wordEnd(letters)
			words = append(words, string(letters[:end]))
			letters = letters[end:]
		}
	}
	return words
}

// Sentence returns a Go name in words, in sentence case: "PublishedAt" is
// "Published at" and "CategoryID" is "Category ID".
func Sentence(name string) string {
	words := Split(name)
	for i, word := range words {
		switch {
		case i == 0:
			words[i] = capitalize(word)
		case !isInitialism(word):
			words[i] = strings.ToLower(word)
		}
	}
	return strings.Join(words, " ")
}

// Title returns a Go name in words, each with a capital: "BlogPost" is
// "Blog Post".
func Title(name string) string {
	words := Split(name)
	for i, word := range words {
		words[i] = capitalize(word)
	}
	return strings.Join(words, " ")
}

// Label returns the label of a field or column that has none of its own: the
// last part of its path in words. "CategoryID" is "Category ID" and
// "Address.City" is "City". A name that isn't a Go name, such as "Full name"
// or "Paid?", is wording already and stays as it is.
func Label(path string) string {
	name := path[strings.LastIndexByte(path, '.')+1:]
	if index := strings.IndexByte(name, '['); index > 0 && strings.HasSuffix(name, "]") {
		name = name[:index]
	}
	if !isName(name) {
		return path
	}
	return Sentence(name)
}

// wordEnd returns where the first word of letters ends.
func wordEnd(letters []rune) int {
	for _, word := range mixedCase {
		end := len(word)
		if len(letters) >= end && string(letters[:end]) == word && (len(letters) == end || !unicode.IsLower(letters[end])) {
			return end
		}
	}
	end := 0
	for end < len(letters) && startsWord(letters[end]) {
		end++
	}
	if end > 1 && end < len(letters) {
		// A plural initialism ("IDs"), or the capital of the next word
		// ("HTMLBody").
		if letters[end] == 's' && (end+1 == len(letters) || startsWord(letters[end+1])) {
			return end + 1
		}
		if unicode.IsUpper(letters[end-1]) {
			return end - 1
		}
	}
	for end < len(letters) && !startsWord(letters[end]) {
		end++
	}
	return end
}

func startsWord(letter rune) bool {
	return unicode.IsUpper(letter) || unicode.IsDigit(letter)
}

// isInitialism reports whether a word is written in capitals, or in more
// than the one a plain word starts with ("ID", "IDs", "X", "OAuth").
func isInitialism(word string) bool {
	capitals, small := 0, 0
	for _, letter := range word {
		if startsWord(letter) {
			capitals++
		} else {
			small++
		}
	}
	return capitals > 1 || small == 0
}

func capitalize(word string) string {
	first, size := utf8.DecodeRuneInString(word)
	return string(unicode.ToUpper(first)) + word[size:]
}

// isName reports whether s could be a Go identifier.
func isName(s string) bool {
	for i, letter := range s {
		if letter != '_' && !unicode.IsLetter(letter) && (i == 0 || !unicode.IsDigit(letter)) {
			return false
		}
	}
	return strings.Trim(s, "_") != ""
}
