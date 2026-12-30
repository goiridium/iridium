package formstate_test

import (
	"testing"

	"github.com/goiridium/iridium/core/formstate"
)

// What a browser sends for each text of a page is what Chromium and WebKit send
// for an input and a textarea that hold it.
func TestABrowserFingerprintIsTheOneOfWhatABrowserSends(t *testing.T) {
	for stored, sent := range map[string]string{
		"Café 東京 😀":          "Café 東京 😀",
		"Caf\xe9 b":          "Caf\uFFFD b",
		"C\xe9":              "C\uFFFD",
		"\xe9\xe9a":          "\uFFFD\uFFFDa",
		"\xf0\x9f\x98a":      "\uFFFDa",
		"a\xf0\x9f\x98":      "a\uFFFD",
		"\x80\x80a":          "\uFFFD\uFFFDa",
		"\xc0\xafa":          "\uFFFD\uFFFDa",
		"\xed\xa0\x80a":      "\uFFFD\uFFFD\uFFFDa",
		"a\x00b":             "a\uFFFDb",
		"a\x00\x00b":         "a\uFFFD\uFFFDb",
		"Caf\xe9\r\nTh\xe9 ": "Caf\uFFFD\r\nTh\uFFFD ",
	} {
		if formstate.BrowserFingerprint([]string{stored}) != formstate.BrowserFingerprint([]string{sent}) {
			t.Errorf("the fingerprint of %q isn't the one of %q, which a browser sends for it", stored, sent)
		}
	}
	if formstate.BrowserFingerprint([]string{"Caf\xe9"}) == formstate.BrowserFingerprint([]string{"Cafe"}) {
		t.Error("a changed text has the fingerprint of the stored one")
	}
}
