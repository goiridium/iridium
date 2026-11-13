package bfield

import (
	"github.com/goiridium/iridium/core/context/ctxBase"
)

type ColorBlockResolvable[Ctx ctxBase.CustomContext] struct{}

func NewColorBlockResolvable[Ctx ctxBase.CustomContext]() *ColorBlockResolvable[Ctx] {
	return &ColorBlockResolvable[Ctx]{}
}

func (c *ColorBlockResolvable[Ctx]) Clone() *ColorBlockResolvable[Ctx] {
	return &ColorBlockResolvable[Ctx]{}
}
