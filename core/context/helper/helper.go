package helper

import (
	"context"

	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/panel"
)

func GetPanel(ctx context.Context) *panel.Panel {
	if ctx == nil {
		logger.Assert("Can not get panel from nil context")
		return nil
	}
	p := ctx.Value("panel")
	if p != "" || p != nil {
		return p.(*panel.Panel)
	} else {
		panic("Could not find panel in context")
	}
}

func GetPanelPath(ctx context.Context) string {
	if ctx == nil {
		logger.Assert("Can not get panel path from nil context")
		return ""
	}
	return ctx.Value("panelPath").(string)
}
