package attributes

import (
	stdcontext "context"

	"github.com/iridiumgo/iridium/i18n"
)

func BulkActionAttributes(postPath string, requiresConfirmation bool, confirmationMsg string, confirmationMsgTitle string, panelPath string, contexts ...stdcontext.Context) map[string]any {
	if postPath == "" {
		return map[string]any{}
	}
	attributes := map[string]any{
		// :hx-post is alpine controlled. We include the table's current url state in the post request
		// so we can allow users to access the table request in actions to do neat things.
		":hx-post":    "wrapServerQueryString(\"" + panelPath + postPath + "\")",
		"hx-trigger":  "click",
		"hx-push-url": "false",
		"hx-swap":     "none",
		":hx-vals":    "getSelectedRowsJSON()",
		":disabled":   "!hasSelectedRows",
		"@click.stop": "",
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
