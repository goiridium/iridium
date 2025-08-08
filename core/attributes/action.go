package attributes

import (
	"net/http"
)

func ActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, r *http.Request) map[string]any {
	panelPrefix := r.Context().Value("panelPath").(string)
	var attributes map[string]any
	attributes = map[string]any{
		"hx-post":     panelPrefix + slug,
		"hx-swap":     "none",
		"hx-push-url": "false",
	}
	if requiresConfirmation {
		attributes["hx-confirm"] = confirmationMsg
	}
	return attributes
}
