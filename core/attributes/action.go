package attributes

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func ActionAttributes(slug string, requiresConfirmation bool, confirmationMsg string, r *http.Request) map[string]any {
	panelPrefix := r.Context().Value(ctxkeys.PanelPath).(string)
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
