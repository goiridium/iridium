package bfield

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/tools"
)

type SwitchBlockResolvable[Ctx context.CustomContext] struct {
	CheckBoxBool tools.Resolvable[Ctx, bool]
}

func NewSwitchBlockResolvable[Ctx context.CustomContext]() *SwitchBlockResolvable[Ctx] {
	return &SwitchBlockResolvable[Ctx]{}
}
