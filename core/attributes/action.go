package attributes

func ActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, confimMsgTitle string, panelPath string) map[string]any {
	var attributes map[string]any
	attributes = map[string]any{
		"hx-post":     panelPath + slug,
		"hx-swap":     "none",
		"hx-push-url": "false",
	}
	if requiresConfirmation {
		attributes["hx-confirm"] = confirmationMsg
		attributes["hx-confirm-title"] = confimMsgTitle
	}
	return attributes
}
