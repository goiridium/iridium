package bfield

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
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
	return registry.MustResolveTypedView(viewname.SwitchBlock, block)
}
