package stats

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
)

type ResolvableStatWidget struct {
	widget.ResolvableWidget
	Type util.Resolvable[context.WidgetContext, string]
	Data util.Resolvable[context.WidgetContext, map[string]any]
}
