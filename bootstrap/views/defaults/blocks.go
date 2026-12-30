package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/layout/menu"
	fieldBlocks "github.com/goiridium/iridium/view/blocks/fields"
	"github.com/goiridium/iridium/view/core/field/layout"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/blocks"
	blocksView "github.com/goiridium/iridium/view/blocks"
)

func blockViews() {
	register(
		views.Button, func(u *blocks.ButtonConcrete) (templ.Component, error) {
			return blocksView.NewButton(u).Component(), nil
		},
	)

	register(
		views.TabButtons,
		func(u *blocks.TabButtonsConcrete) (templ.Component, error) {
			return blocksView.NewTabButtons(u).Component(), nil
		},
	)

	register(
		views.Menu, func(u *menu.MenuConcrete) (templ.Component, error) {
			return layout.NewMenu(u).UserMenuComponent(), nil
		},
	)
	register(
		views.MenuAction, func(u *actions.MenuActionConcrete) (templ.Component, error) {
			return layout.NewMenuAction(u.IActionConcrete.GetButtonBlock()).Component(), nil
		},
	)

	register(
		views.InputBlock, func(u bfield.ITextInputBlock) (templ.Component, error) {
			return fieldBlocks.NewInput(u).Component(), nil
		},
	)

	register(
		views.SwitchBlock, func(u bfield.ISwitchBlock) (templ.Component, error) {
			return fieldBlocks.NewSwitch(u).Component(), nil
		},
	)

	register(
		views.RangeBlock, func(u bfield.IRangeBlock) (templ.Component, error) {
			return fieldBlocks.NewRange(u).Component(), nil
		},
	)

	register(
		views.ColorBlock, func(u bfield.IColorBlock) (templ.Component, error) {
			return fieldBlocks.NewColor(u).Component(), nil
		},
	)

	// bootstrap.RegisterNamedView(
	//	views.RadioBlock, func(u field.IRadioBlock) (templ.Component, error) {
	//		return fieldBlocks.NewRadio(u).Component(), nil
	//	},
	// )

	register(
		views.SelectNativeBlock, func(u bfield.ISelectNativeBlock) (templ.Component, error) {
			return fieldBlocks.NewSelectNative(u).Component(), nil
		},
	)
	register(
		views.SelectBlock, func(u bfield.ISelectBlock) (templ.Component, error) {
			return fieldBlocks.NewSelect(u).Component(), nil
		},
	)
	register(
		views.SelectSearch, func(u collections.IOrderedMap[string, string]) (templ.Component, error) {
			return fieldBlocks.SelectOptions(u), nil
		},
	)
	register(
		views.TextAreaBlock, func(u bfield.ITextAreaBlock) (templ.Component, error) {
			return fieldBlocks.NewTextArea(u).Component(), nil
		},
	)
	register(
		views.TimePickerBlock, func(u bfield.ITimeBlock) (templ.Component, error) {
			return fieldBlocks.NewTime(u).Component(), nil
		},
	)

	register(
		views.RadioBlock, func(u bfield.IRadioBlock) (templ.Component, error) {
			return fieldBlocks.NewRadio(u).Component(), nil
		},
	)
}
