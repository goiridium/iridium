package bfield

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type ISwitchBlock interface {
	IFieldBlock
	IsCheckBox() bool
	IsSwitched() bool
	BlockComponent(block ISwitchBlock) templ.Component
}

type SwitchBlock struct {
	CheckBoxBool bool
}

func NewSwitchBlock() *SwitchBlock {
	return &SwitchBlock{}
}

func (sb *SwitchBlock) IsCheckBox() bool {
	return sb.CheckBoxBool
}

func (sb *SwitchBlock) BlockComponent(block ISwitchBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.SwitchBlock, block)
}
