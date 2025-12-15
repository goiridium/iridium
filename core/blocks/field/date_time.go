package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/view/icon"
	"github.com/iridiumgo/iridium/view/icon/icons"
)

type IDateTimeBlock interface {
	IFieldBlock
	GetMode() config.FlatpickrMode
	GetCustomConfig() map[string]any
	GetPrefixIcon() *icon.Icon
	GetPostfixIcon() *icon.Icon
	BlockComponent(block IDateTimeBlock) templ.Component
}

type DateTimeBlock struct {
	ModeConst       config.FlatpickrMode
	CustomConfigMap map[string]any
	PrefixIconObj   *icon.Icon
	PostfixIconObj  *icon.Icon
}

func NewDateTimeBlock() *DateTimeBlock {
	return &DateTimeBlock{
		ModeConst:       config.ModeSingle,
		CustomConfigMap: make(map[string]any),
		PrefixIconObj:   icons.Calendar,
	}
}

func (dtb *DateTimeBlock) GetMode() config.FlatpickrMode {
	return dtb.ModeConst
}

func (dtb *DateTimeBlock) GetCustomConfig() map[string]any {
	return dtb.CustomConfigMap
}

func (dtb *DateTimeBlock) GetPrefixIcon() *icon.Icon {
	return dtb.PrefixIconObj
}

func (dtb *DateTimeBlock) GetPostfixIcon() *icon.Icon {
	return dtb.PostfixIconObj
}

func (dtb *DateTimeBlock) BlockComponent(block IDateTimeBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.DateTimePickerBlock, block)
}
