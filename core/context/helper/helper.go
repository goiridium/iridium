package helper

import (
	"context"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/panel"
)

// GetPanel extracts the active *panel.Panel from a request context. The panel
// is injected by the panel router middleware, so this only succeeds inside a
// handler registered through Panel.RegisterRoutes.
//
// Failure modes (missing context, missing value, wrong type) all route through
// logger.Assert: hard panic in dev when EnableInternalAsserts is on so the bug
// is caught immediately, and a logged error + nil return in prod so the
// request degrades instead of crashing.
func GetPanel(ctx context.Context) *panel.Panel {
	if ctx == nil {
		logger.Assert("Can not get panel from nil context")
		return nil
	}
	p := ctx.Value(ctxkeys.Panel)
	if p == nil {
		logger.Assert("Could not find panel in context")
		return nil
	}
	panelPtr, ok := p.(*panel.Panel)
	if !ok {
		logger.Assert("panel in context is not *panel.Panel")
		return nil
	}
	return panelPtr
}

// GetPanelPath extracts the URL prefix of the active panel from a request
// context. Same lifecycle and failure semantics as GetPanel.
func GetPanelPath(ctx context.Context) string {
	if ctx == nil {
		logger.Assert("Can not get panel path from nil context")
		return ""
	}
	val := ctx.Value(ctxkeys.PanelPath)
	if val == nil {
		logger.Assert("Could not find panel path in context")
		return ""
	}
	panelPath, ok := val.(string)
	if !ok {
		logger.Assert("panelPath in context is not string")
		return ""
	}
	return panelPath
}
