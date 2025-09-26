package helper

import (
	"context"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/panel"
)

func GetPanel(ctx context.Context) *panel.Panel {
	if ctx == nil {
		logger.Assert("Can not get panel from nil context")
		return nil
	}
	p := ctx.Value(ctxkeys.Panel)
	if p == nil {
		panic("Could not find panel in context")
	}
	panelPtr, ok := p.(*panel.Panel)
	if !ok {
		panic("panel in context is not *panel.Panel")
	}
	return panelPtr
}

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
		panic("panelPath in context is not string")
	}
	return panelPath
}
