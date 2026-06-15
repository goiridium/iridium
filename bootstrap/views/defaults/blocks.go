package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/layout/menu"
	fieldBlocks "github.com/iridiumgo/iridium/view/blocks/fields"
	"github.com/iridiumgo/iridium/view/core/field/layout"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks"
	blocksView "github.com/iridiumgo/iridium/view/blocks"
)

func blockViews() {
	bootstrap.RegisterNamedView(
		views.Button, func(u *blocks.ButtonConcrete) (templ.Component, error) {
			return blocksView.NewButton(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView(
		views.TabButtons,
		func(u *blocks.TabButtonsConcrete) (templ.Component, error) {
			return blocksView.NewTabButtons(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView(
		views.Menu, func(u *menu.MenuConcrete) (templ.Component, error) {
			return layout.NewMenu(u).UserMenuComponent(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.MenuAction, func(u *actions.MenuActionConcrete) (templ.Component, error) {
			return layout.NewMenuAction(u.IActionConcrete.GetButtonBlock()).Component(), nil
		},
	)

	bootstrap.RegisterNamedView(
		views.InputBlock, func(u bfield.ITextInputBlock) (templ.Component, error) {
			return fieldBlocks.NewInput(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView(
		views.SwitchBlock, func(u bfield.ISwitchBlock) (templ.Component, error) {
			return fieldBlocks.NewSwitch(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView(
		views.RangeBlock, func(u bfield.IRangeBlock) (templ.Component, error) {
			return fieldBlocks.NewRange(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView(
		views.ColorBlock, func(u bfield.IColorBlock) (templ.Component, error) {
			return fieldBlocks.NewColor(u).Component(), nil
		},
	)

	// bootstrap.RegisterNamedView(
	//	views.RadioBlock, func(u field.IRadioBlock) (templ.Component, error) {
	//		return fieldBlocks.NewRadio(u).Component(), nil
	//	},
	// )

	bootstrap.RegisterNamedView(
		views.SelectNativeBlock, func(u bfield.ISelectNativeBlock) (templ.Component, error) {
			return fieldBlocks.NewSelectNative(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.SelectBlock, func(u bfield.ISelectBlock) (templ.Component, error) {
			return fieldBlocks.NewSelect(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[collections.IOrderedMap[string, string]](
		views.SelectSearch, func(u collections.IOrderedMap[string, string]) (templ.Component, error) {
			return fieldBlocks.SelectOptions(u), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TextAreaBlock, func(u bfield.ITextAreaBlock) (templ.Component, error) {
			return fieldBlocks.NewTextArea(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TimePickerBlock, func(u bfield.ITimeBlock) (templ.Component, error) {
			return fieldBlocks.NewTime(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView(
		views.RadioBlock, func(u bfield.IRadioBlock) (templ.Component, error) {
			return fieldBlocks.NewRadio(u).Component(), nil
		},
	)
}
