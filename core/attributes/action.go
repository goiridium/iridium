package attributes

import (
	stdcontext "context"
	"fmt"
	"strings"
	"unicode"

	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/request"
)

func ActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, confirmationMsgTitle string, panelPath string, contexts ...stdcontext.Context) map[string]any {
	var attributes map[string]any
	attributes = map[string]any{
		"hx-post":     panelPath + slug,
		"hx-swap":     "none",
		"hx-push-url": "false",
	}
	if requiresConfirmation {
		if confirmationMsgTitle == "" {
			confirmationMsgTitle = i18n.T(contextFor(contexts), "ui.confirm.title")
		}
		attributes["hx-confirm"] = confirmationText(confirmationMsg, contexts)
		attributes["hx-confirm-title"] = confirmationMsgTitle
	}
	return attributes
}

// confirmationText is the hx-confirm value for message: the message, or the
// default one when it is empty or htmx would run it as script (a js: or
// javascript: value).
func confirmationText(message string, contexts []stdcontext.Context) string {
	lower := strings.ToLower(strings.TrimLeftFunc(message, unicode.IsSpace))
	if message == "" || strings.HasPrefix(lower, "js:") || strings.HasPrefix(lower, "javascript:") {
		return i18n.T(contextFor(contexts), "ui.confirm.message")
	}
	return message
}

// TableRowActionAttributes are ActionAttributes for an action inside a table
// (a row or header action): its URL carries the table's current state
// (search, filters, sort, page and front-end id), which the action's context
// reads.
func TableRowActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, confirmationMsgTitle string, panelPath string, contexts ...stdcontext.Context) map[string]any {
	attr := ActionAttributes(slug, requiresConfirmation, confirmationMsg, confirmationMsgTitle, panelPath, contexts...)
	postWithTableState(attr, panelPath+slug)
	return attr
}

// postWithTableState makes a button in a table post to url with the table's
// current state. The address stands beside the expression, which is then the
// same for every row: Alpine compiles each expression it meets and keeps it
// for as long as the page is open, and a live table goes on getting new rows.
func postWithTableState(attr map[string]any, url string) {
	attr["data-action-url"] = url
	attr[":hx-post"] = "wrapServerQueryString($el.dataset.actionUrl)"
}

// WithRowIndex makes a row action's button post its row's index (see
// request.RowIndex).
func WithRowIndex(attr map[string]any, index int) map[string]any {
	attr["hx-vals"] = fmt.Sprintf(`{"%s": %d}`, request.RowIndexParam, index)
	return attr
}

// WithConfirmationButton labels the confirm button of the dialog attr's
// action opens, if it opens one.
func WithConfirmationButton(attr map[string]any, label string) map[string]any {
	if _, asks := attr["hx-confirm"]; asks && label != "" {
		attr["hx-confirm-button"] = label
	}
	return attr
}

func contextFor(contexts []stdcontext.Context) stdcontext.Context {
	if len(contexts) == 0 {
		return nil
	}
	return contexts[0]
}
