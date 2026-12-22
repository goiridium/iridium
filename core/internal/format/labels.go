package format

import (
	"context"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/i18n"
)

// Bool returns the word for a bool in the request's language.
func Bool(ctx context.Context, on bool) string {
	if on {
		return i18n.T(ctx, "ui.display.true")
	}
	return i18n.T(ctx, "ui.display.false")
}

// Labels is what a table cell or a display field shows in place of its value.
// The value itself, which callbacks, filters and forms use, stays as it is
// stored.
type Labels struct {
	// OptionsMap holds the labels of the values that have one, by value.
	OptionsMap collections.IOrderedMap[string, string]
	// BoolBool shows a stored "true" or "false" as the word in the reader's
	// language. It is set for a model's bool, unless the app maps the value.
	BoolBool bool
}

// Label returns the text shown for value, the label of its option or the word
// for a bool in the request's language, and false for a value shown as it is.
func (l Labels) Label(ctx context.Context, value string) (string, bool) {
	if l.OptionsMap != nil {
		if label, ok := l.OptionsMap.Get(value); ok {
			return label, true
		}
	}
	if l.BoolBool && (value == "true" || value == "false") {
		return Bool(ctx, value == "true"), true
	}
	return "", false
}
