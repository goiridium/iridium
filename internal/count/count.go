// Package count writes the counts in Iridium's own text: a table's total and
// page numbers, the rows an action skipped, unread notifications.
package count

import (
	"context"
	"fmt"
	"io"

	"github.com/goiridium/iridium/i18n"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Text writes n as a number column does, with the separators and digits of
// ctx's language: "1,234" in English, "1.234" in German.
func Text(ctx context.Context, n int64) string {
	tag, err := language.Parse(i18n.Locale(ctx))
	if err != nil {
		tag = language.English
	}
	return message.NewPrinter(tag).Sprintf("%d", n)
}

// Arg is Text as a message's argument: the message may take it with %d, as an
// app's own catalogue does, or with %s.
func Arg(ctx context.Context, n int64) fmt.Formatter {
	return arg(Text(ctx, n))
}

type arg string

func (a arg) Format(state fmt.State, _ rune) {
	_, _ = io.WriteString(state, string(a))
}
