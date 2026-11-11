package bfield

import (
	"github.com/goiridium/iridium/core/context"
)

type ColorBlockResolvable[Ctx context.CustomContext] struct{}

func NewColorBlockResolvable[Ctx context.CustomContext]() *ColorBlockResolvable[Ctx] {
	return &ColorBlockResolvable[Ctx]{}
}

func (c *ColorBlockResolvable[Ctx]) Clone() *ColorBlockResolvable[Ctx] {
	return &ColorBlockResolvable[Ctx]{}
}
