package bfield

import (
	"github.com/goiridium/iridium/core/context/ctxbase"
)

type ColorBlockResolvable[Ctx ctxbase.CustomContext] struct{}

func NewColorBlockResolvable[Ctx ctxbase.CustomContext]() *ColorBlockResolvable[Ctx] {
	return &ColorBlockResolvable[Ctx]{}
}

func (c *ColorBlockResolvable[Ctx]) Clone() *ColorBlockResolvable[Ctx] {
	return &ColorBlockResolvable[Ctx]{}
}
