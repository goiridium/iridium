package bfield

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type IRadioBlock interface {
	IFieldBlock
	GetOptions() collections.IOrderedMap[string, string]
	GetOptionAttributes() map[string]templ.Attributes
	GetDescriptions() map[string]string
	IsGrouped() bool
	IsMultiple() bool
	BlockComponent(block IRadioBlock) templ.Component
}

type RadioBlock struct {
	OptionsMap          collections.IOrderedMap[string, string]
	OptionAttributesMap map[string]templ.Attributes
	DescriptionsMap     map[string]string
	GroupedBool         bool
	MultipleBool        bool
}

func NewRadioBlock() *RadioBlock {
	return &RadioBlock{
		OptionsMap:          collections.NewOrderedMap[string, string](),
		OptionAttributesMap: map[string]templ.Attributes{},
		DescriptionsMap:     map[string]string{},
	}
}

func (rb *RadioBlock) GetOptions() collections.IOrderedMap[string, string] {
	return rb.OptionsMap
}

func (rb *RadioBlock) GetOptionAttributes() map[string]templ.Attributes {
	return rb.OptionAttributesMap
}

func (rb *RadioBlock) GetDescriptions() map[string]string {
	return rb.DescriptionsMap
}

func (rb *RadioBlock) IsGrouped() bool {
	return rb.GroupedBool
}

func (rb *RadioBlock) IsMultiple() bool {
	return rb.MultipleBool
}

func (rb *RadioBlock) BlockComponent(block IRadioBlock) templ.Component {
	return registry.MustResolveTypedView(viewname.RadioBlock, block)
}
