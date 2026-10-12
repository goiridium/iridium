package attributes

import (
	stdcontext "context"
	"fmt"

	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/request"
)

func ActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, confirmationMsgTitle string, panelPath string, contexts ...stdcontext.Context) map[string]any {
	var attributes map[string]any
	attributes = map[string]any{
		"hx-post":     panelPath + slug,
		"hx-swap":     "none",
		"hx-push-url": "false",
	}
	if requiresConfirmation {
		if confirmationMsg == "" {
			confirmationMsg = i18n.T(contextFor(contexts), "ui.confirm.message")
		}
		if confirmationMsgTitle == "" {
			confirmationMsgTitle = i18n.T(contextFor(contexts), "ui.confirm.title")
		}
		attributes["hx-confirm"] = confirmationMsg
		attributes["hx-confirm-title"] = confirmationMsgTitle
	}
	return attributes
}

// TableRowActionAttributes are ActionAttributes for an action inside a table
// (a row or header action): its URL carries the table's current state
// (search, filters, sort, page and front-end id), which the action's context
// reads.
func TableRowActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, confirmationMsgTitle string, panelPath string, contexts ...stdcontext.Context) map[string]any {
	attr := ActionAttributes(slug, requiresConfirmation, confirmationMsg, confirmationMsgTitle, panelPath, contexts...)
	attr[":hx-post"] = "wrapServerQueryString(\"" + panelPath + slug + "\")"
	return attr
}

// WithRowIndex makes a row action's button post its row's index (see
// request.RowIndex).
func WithRowIndex(attr map[string]any, index int) map[string]any {
	attr["hx-vals"] = fmt.Sprintf(`{"%s": %d}`, request.RowIndexParam, index)
	return attr
}

func contextFor(contexts []stdcontext.Context) stdcontext.Context {
	if len(contexts) == 0 {
		return nil
	}
	return contexts[0]
}
