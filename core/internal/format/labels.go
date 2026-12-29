package format

import (
	"context"
	"strings"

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
	if label, ok := l.option(value); ok {
		return label, true
	}
	if l.BoolBool && (value == "true" || value == "false") {
		return Bool(ctx, value == "true"), true
	}
	return "", false
}

// Shown returns the items of a list that show something: all but its blank
// ones, which show only the label an option gives them.
func (l Labels) Shown(items []string) []string {
	shown := make([]string, 0, len(items))
	for _, item := range items {
		if IsBlank(item) {
			if _, labelled := l.option(item); !labelled {
				continue
			}
		}
		shown = append(shown, item)
	}
	return shown
}

func (l Labels) option(value string) (string, bool) {
	if l.OptionsMap == nil {
		return "", false
	}
	return l.OptionsMap.Get(value)
}

// JoinList returns the items of a list as one text.
func JoinList(items []string) string {
	var text strings.Builder
	for i, item := range items {
		if i < len(items)-1 {
			item = Affix("", item, ", ")
		}
		text.WriteString(item)
	}
	return text.String()
}
