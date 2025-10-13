package actions

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type ActionResolvable[Context context.CustomContext] struct {
	ActionRouting
	TextStr util.Resolvable[Context, string]
}
