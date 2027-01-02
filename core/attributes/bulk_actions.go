package attributes

import (
	stdcontext "context"

	"github.com/goiridium/iridium/i18n"
)

func BulkActionAttributes(postPath string, requiresConfirmation bool, confirmationMsg string, confirmationMsgTitle string, panelPath string, contexts ...stdcontext.Context) map[string]any {
	if postPath == "" {
		return map[string]any{}
	}
	attributes := map[string]any{
		"hx-trigger":  "click",
		"hx-push-url": "false",
		"hx-swap":     "none",
		":hx-vals":    "getSelectedRowsJSON()",
		":disabled":   "!hasSelectedRows",
		"@click.stop": "",
	}
	postWithTableState(attributes, panelPath+postPath)
	if requiresConfirmation {
		if confirmationMsgTitle == "" {
			confirmationMsgTitle = i18n.T(contextFor(contexts), "ui.confirm.title")
		}
		attributes["hx-confirm"] = confirmationText(confirmationMsg, contexts)
		if attributes["hx-confirm"] != confirmationMsg {
			// In place of the default message, the table says how many rows
			// are selected.
			attributes[":hx-confirm"] = "selectedRowsConfirmation()"
		}
		attributes["hx-confirm-title"] = confirmationMsgTitle
	}
	return attributes
}
