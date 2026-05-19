package bfield

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/collections"
)

type ISelectNativeBlock interface {
	IFieldBlock
	GetOptions() collections.IOrderedMap[string, string]
	BlockComponent(block ISelectNativeBlock) templ.Component
}

type SelectNativeBlock struct {
	OptionsArr collections.IOrderedMap[string, string]
}

func NewSelectNativeBlock() *SelectNativeBlock {
	return &SelectNativeBlock{
		OptionsArr: collections.NewOrderedMap[string, string](),
	}
}

func (snb *SelectNativeBlock) GetOptions() collections.IOrderedMap[string, string] {
	return snb.OptionsArr
}

func (snb *SelectNativeBlock) BlockComponent(block ISelectNativeBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.SelectNativeBlock, block)
}
