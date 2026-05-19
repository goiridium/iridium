package bfield

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type IColorBlock interface {
	IFieldBlock
	BlockComponent(block IColorBlock) templ.Component
}

type ColorBlock struct{}

func NewColorBlock() *ColorBlock {
	return &ColorBlock{}
}

func (cb *ColorBlock) BlockComponent(block IColorBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.ColorBlock, block)
}
