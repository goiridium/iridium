package attributes

import "github.com/iridiumgo/iridium/i18n"

func ActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, confirmationMsgTitle string, panelPath string) map[string]any {
	var attributes map[string]any
	attributes = map[string]any{
		"hx-post":     panelPath + slug,
		"hx-swap":     "none",
		"hx-push-url": "false",
	}
	if requiresConfirmation {
		if confirmationMsg == "" {
			confirmationMsg = i18n.T("ui.confirm.message")
		}
		if confirmationMsgTitle == "" {
			confirmationMsgTitle = i18n.T("ui.confirm.title")
		}
		attributes["hx-confirm"] = confirmationMsg
		attributes["hx-confirm-title"] = confirmationMsgTitle
	}
	return attributes
}

func TableRowActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, confirmationMsgTitle string, panelPath string) map[string]any {
	// The same as above, but this action need to grab its closes table's request state.
	// Note: end users could probably get this by just grabbing their referrer url from the headers and grepping for their
	// feid if relevant, but i figure we can do it for them. Makes their lives easier (and mine)
	attr := ActionAttributes(slug, requiresConfirmation, confirmationMsg, confirmationMsgTitle, panelPath)
	attr[":hx-post"] = "wrapServerQueryString(\"" + panelPath + slug + "\")"
	return attr
}
