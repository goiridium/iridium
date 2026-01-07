package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/view/core/field/layout"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks"
	blocksView "github.com/iridiumgo/iridium/view/blocks"
	fieldBlocks "github.com/iridiumgo/iridium/view/blocks/fields"
)

func blockViews() {
	bootstrap.RegisterNamedView[*blocks.ButtonConcrete](
		views.Button, func(u *blocks.ButtonConcrete) (templ.Component, error) {
			return blocksView.NewButton(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*blocks.TabButtonsConcrete](
		views.TabButtons,
		func(u *blocks.TabButtonsConcrete) (templ.Component, error) {
			return blocksView.NewTabButtons(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*menu.MenuConcrete](
		views.Menu, func(u *menu.MenuConcrete) (templ.Component, error) {
			return layout.NewMenu(u).UserMenuComponent(), nil
		},
	)
	bootstrap.RegisterNamedView[*menu.MenuActionConcrete](
		views.MenuAction, func(u *menu.MenuActionConcrete) (templ.Component, error) {
			return templ.NopComponent, nil // TODO UPDATE
			//return layout.NewMenuAction(&u.ButtonObj).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[field.ITextInputBlock](
		views.InputBlock, func(u field.ITextInputBlock) (templ.Component, error) {
			return fieldBlocks.NewInput(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[field.ISwitchBlock](
		views.SwitchBlock, func(u field.ISwitchBlock) (templ.Component, error) {
			return fieldBlocks.NewSwitch(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[field.IRangeBlock](
		views.RangeBlock, func(u field.IRangeBlock) (templ.Component, error) {
			return fieldBlocks.NewRange(u).Component(), nil
		},
	)

	//bootstrap.RegisterNamedView[field.IRadioBlock](
	//	views.RadioBlock, func(u field.IRadioBlock) (templ.Component, error) {
	//		return fieldBlocks.NewRadio(u).Component(), nil
	//	},
	//)

	bootstrap.RegisterNamedView[field.ISelectNativeBlock](
		views.SelectNativeBlock, func(u field.ISelectNativeBlock) (templ.Component, error) {
			return fieldBlocks.NewSelectNative(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[field.ISelectBlock](
		views.SelectBlock, func(u field.ISelectBlock) (templ.Component, error) {
			return fieldBlocks.NewSelect(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[collections.IOrderedMap[string, string]](
		views.SelectSearch, func(u collections.IOrderedMap[string, string]) (templ.Component, error) {
			return fieldBlocks.SelectOptions(u), nil
		},
	)
	bootstrap.RegisterNamedView[field.ITextAreaBlock](
		views.TextAreaBlock, func(u field.ITextAreaBlock) (templ.Component, error) {
			return fieldBlocks.NewTextArea(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[field.ITimeBlock](
		views.TimePickerBlock, func(u field.ITimeBlock) (templ.Component, error) {
			return fieldBlocks.NewTime(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[field.IRadioBlock](
		views.RadioBlock, func(u field.IRadioBlock) (templ.Component, error) {
			return fieldBlocks.NewRadio(u).Component(), nil
		},
	)
}
