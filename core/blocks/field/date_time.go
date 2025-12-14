package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field/components/config"
)

type IDateTimeBlock interface {
	IFieldBlock
	GetMode() config.FlatpickrMode
	GetCustomConfig() map[string]any
	BlockComponent(block IDateTimeBlock) templ.Component
}

type DateTimeBlock struct {
	ModeConst       config.FlatpickrMode
	CustomConfigMap map[string]any
}

func NewDateTimeBlock() *DateTimeBlock {
	return &DateTimeBlock{
		ModeConst:       config.ModeSingle,
		CustomConfigMap: make(map[string]any),
	}
}

func (dtb *DateTimeBlock) GetMode() config.FlatpickrMode {
	return dtb.ModeConst
}

func (dtb *DateTimeBlock) GetCustomConfig() map[string]any {
	return dtb.CustomConfigMap
}

func (dtb *DateTimeBlock) BlockComponent(block IDateTimeBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.DateTimePickerBlock, block)
}
