package bfield

import (
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/tools"
)

type SwitchBlockResolvable[Ctx ctxbase.CustomContext] struct {
	CheckboxBool tools.Resolvable[Ctx, bool]
}

func NewSwitchBlockResolvable[Ctx ctxbase.CustomContext]() *SwitchBlockResolvable[Ctx] {
	return &SwitchBlockResolvable[Ctx]{}
}

func (r *SwitchBlockResolvable[Ctx]) Clone() *SwitchBlockResolvable[Ctx] {
	return &SwitchBlockResolvable[Ctx]{
		CheckboxBool: r.CheckboxBool,
	}
}
