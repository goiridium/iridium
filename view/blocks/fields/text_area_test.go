package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium/core/field/components"
)

// The HTML parser drops one newline right after <textarea>, so a value that
// starts with a newline lost it in the browser and was saved without it (a
// read-only textarea failed every save instead).
func TestTextAreaShowsItsValueExactly(t *testing.T) {
	for _, value := range []string{"\nnotes", "\n\ntwo blank lines", "notes", "line one\nline two", "", " spaced", "<b>&amp;</b>"} {
		for _, readOnly := range []bool{false, true} {
			concrete := components.NewTextAreaConcrete("Notes")
			if readOnly {
				concrete.ReadOnly()
			}
			concrete.SetValue([]string{value})
			var output bytes.Buffer
			if err := NewTextArea(concrete).Component().Render(context.Background(), &output); err != nil {
				t.Fatalf("render textarea: %v", err)
			}
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(output.String()))
			if err != nil {
				t.Fatalf("parse textarea: %v", err)
			}
			if got := doc.Find("textarea").Text(); got != value {
				t.Errorf("read-only %v: the browser shows %q for %q (%s)", readOnly, got, value, output.String())
			}
		}
	}
}
