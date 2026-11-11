package root

import (
	"context"
	"encoding/json"

	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/network/routes"
)

// contentNavigation reports whether the request replaces a standalone page's
// #content (ctx.Reload, a form's reload after submit), which the page answers
// with its content alone: Root leaves out the document, and StandaloneShell
// its wrappers.
func contentNavigation(ctx context.Context) bool {
	navigated, _ := ctx.Value(ctxkeys.ContentNavigation).(bool)
	standalone, _ := ctx.Value(ctxkeys.StandalonePage).(bool)
	return navigated && standalone
}

// standaloneSSERoute is the notification stream of the panel serving a
// standalone page, as data-sse-route reads it.
func standaloneSSERoute(panelPath string) string {
	route, _ := json.Marshal(panelPath + routes.SSERoute)
	return string(route)
}
