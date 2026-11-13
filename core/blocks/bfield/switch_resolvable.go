package bfield

import (
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/tools"
)

type SwitchBlockResolvable[Ctx ctxBase.CustomContext] struct {
	CheckboxBool tools.Resolvable[Ctx, bool]
}

func NewSwitchBlockResolvable[Ctx ctxBase.CustomContext]() *SwitchBlockResolvable[Ctx] {
	return &SwitchBlockResolvable[Ctx]{}
}

func (r *SwitchBlockResolvable[Ctx]) Clone() *SwitchBlockResolvable[Ctx] {
	return &SwitchBlockResolvable[Ctx]{
		CheckboxBool: r.CheckboxBool,
	}
}
