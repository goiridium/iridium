package rules

import (
	"fmt"
	"strconv"
	"strings"
)

// maxListItemsInMessage caps how many entries of a list-based rule (In, NotIn,
// StartsWith, EndsWith, …) are spelled out in a validation message. Long
// allow/deny lists would otherwise produce enormous, unreadable errors.
const maxListItemsInMessage = 5

// summarizeList joins items with ", " for use inside a validation message,
// truncating to maxListItemsInMessage entries and appending a "(+N more)"
// summary when the list is longer. Short lists are joined verbatim, so existing
// behaviour is unchanged below the cap.
func summarizeList(items []string) string {
	if len(items) <= maxListItemsInMessage {
		return strings.Join(items, ", ")
	}
	shown := strings.Join(items[:maxListItemsInMessage], ", ")
	return fmt.Sprintf("%s … (+%d more)", shown, len(items)-maxListItemsInMessage)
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
