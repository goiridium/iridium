package rules

import (
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/i18n"
)

// maxListItemsInMessage caps how many entries of a list-based rule (In, NotIn,
// StartsWith, EndsWith, …) are spelled out in a validation message. Long
// allow/deny lists would otherwise produce enormous, unreadable errors.
const maxListItemsInMessage = 5

// summarizeList joins items with ", " for use inside a validation message,
// truncating to maxListItemsInMessage entries and appending a "(+N more)"
// summary in ctx's language when the list is longer.
func summarizeList(ctx ctxrules.ICtxRule, items []string) string {
	if len(items) <= maxListItemsInMessage {
		return strings.Join(items, ", ")
	}
	shown := strings.Join(items[:maxListItemsInMessage], ", ")
	more := format.Number(strconv.Itoa(len(items)-maxListItemsInMessage), i18n.Locale(ctxrules.Context(ctx)))
	return i18n.T(ctx, "validation.list_more", shown, more)
}

// listMessage is the message of a rule that compares values with a list: the
// catalogue's key, key_one for a list of one item, or key_all when the field
// holds several values. A field that words key itself words all three, unless
// it gives the other its own wording too.
func listMessage(ctx ctxrules.ICtxRule, key string, items []string, several bool) string {
	variant := key
	switch {
	case len(items) == 1:
		variant += "_one"
	case several:
		variant += "_all"
	}
	if hasOwnMessage(ctx, key) && !hasOwnMessage(ctx, variant) {
		variant = key
	}
	return Message(ctx, variant, summarizeList(ctx, items))
}

// hasOwnMessage reports whether the field being validated words key itself.
func hasOwnMessage(ctx ctxrules.ICtxRule, key string) bool {
	messages, ok := ctx.(ctxrules.IValidationMessages)
	if !ok {
		return false
	}
	_, ok = messages.ValidationMessage(key)
	return ok
}

// GetDecimalPlaces returns the number of digits after the decimal point.
func GetDecimalPlaces(f float64) int {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	i := strings.Index(s, ".")
	if i == -1 {
		return 0
	}
	return len(s) - i - 1
}

func w(x string) []string {
	return []string{x}
}
