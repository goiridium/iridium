package attributes

func ActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, confimMsgTitle string, panelPath string) map[string]any {
	var attributes map[string]any
	attributes = map[string]any{
		"hx-post":     panelPath + slug,
		"hx-swap":     "none",
		"hx-push-url": "false",
	}
	if requiresConfirmation {
		if confirmationMsg == "" {
			confirmationMsg = "Are you sure you want to continue?"
		}
		if confimMsgTitle == "" {
			confimMsgTitle = "Please confirm"
		}
		attributes["hx-confirm"] = confirmationMsg
		attributes["hx-confirm-title"] = confimMsgTitle
	}
	return attributes
}
