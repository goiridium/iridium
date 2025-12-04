package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/collections"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/field/components"
	blockComponents "github.com/iridiumgo/iridium/view/blocks"
	viewComponents "github.com/iridiumgo/iridium/view/core/field/components"
)

func fieldViews() {
	bootstrap.RegisterNamedView[*blocks.ButtonConcrete](
		views.Button, func(u *blocks.ButtonConcrete) (templ.Component, error) {
			return blockComponents.NewButton(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.InputConcrete](
		views.Input, func(u *components.InputConcrete) (templ.Component, error) {
			return viewComponents.NewInput(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.SelectConcrete](
		views.Select, func(u *components.SelectConcrete) (templ.Component, error) {
			return viewComponents.NewSelect(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.SelectNativeConcrete](
		views.SelectNative, func(u *components.SelectNativeConcrete) (templ.Component, error) {
			return viewComponents.NewSelectNative(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.SwitchConcrete](
		views.Switch, func(u *components.SwitchConcrete) (templ.Component, error) {
			return viewComponents.NewSwitch(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.RadioConcrete](
		views.Radio, func(u *components.RadioConcrete) (templ.Component, error) {
			return viewComponents.NewRadio(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.RangeConcrete](
		views.Range, func(u *components.RangeConcrete) (templ.Component, error) {
			return viewComponents.NewRange(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.DateTimeConcrete](
		views.DateTimePicker, func(u *components.DateTimeConcrete) (templ.Component, error) {
			return viewComponents.NewDateTimePicker(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.TextAreaConcrete](
		views.TextArea, func(u *components.TextAreaConcrete) (templ.Component, error) {
			return viewComponents.NewTextArea(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.FileUploadConcrete](
		views.FileUpload, func(u *components.FileUploadConcrete) (templ.Component, error) {
			return viewComponents.NewFileUpload(u).Component(), nil
		},
	)

	// Handle Select search results
	bootstrap.RegisterNamedView[collections.IOrderedMap[string, string]](
		views.SelectSearch, func(u collections.IOrderedMap[string, string]) (templ.Component, error) {
			return viewComponents.SelectOptions(u), nil
		},
	)
}
