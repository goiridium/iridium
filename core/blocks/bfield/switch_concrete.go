package bfield

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type ISwitchBlock interface {
	IFieldBlock
	IsCheckbox() bool
	IsSwitched() bool
	BlockComponent(block ISwitchBlock) templ.Component
}

type SwitchBlock struct {
	CheckboxBool bool
}

func NewSwitchBlock() *SwitchBlock {
	return &SwitchBlock{}
}

func (sb *SwitchBlock) IsCheckbox() bool {
	return sb.CheckboxBool
}

func (sb *SwitchBlock) BlockComponent(block ISwitchBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.SwitchBlock, block)
}
