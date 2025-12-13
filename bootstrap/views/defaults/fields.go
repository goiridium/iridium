package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/collections"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field/components"
	viewComponents "github.com/iridiumgo/iridium/view/core/field/components"
)

func fieldViews() {

	bootstrap.RegisterNamedView[*components.InputConcrete](
		views.FormInput, func(u *components.InputConcrete) (templ.Component, error) {
			return viewComponents.NewInput(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.SelectConcrete](
		views.FormSelect, func(u *components.SelectConcrete) (templ.Component, error) {
			return viewComponents.NewSelect(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.SelectNativeConcrete](
		views.FormSelectNative, func(u *components.SelectNativeConcrete) (templ.Component, error) {
			return viewComponents.NewSelectNative(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.SwitchConcrete](
		views.FormSwitch, func(u *components.SwitchConcrete) (templ.Component, error) {
			return viewComponents.NewSwitch(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.RadioConcrete](
		views.FormRadio, func(u *components.RadioConcrete) (templ.Component, error) {
			return viewComponents.NewRadio(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.RangeConcrete](
		views.FormRange, func(u *components.RangeConcrete) (templ.Component, error) {
			return viewComponents.NewRange(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.DateTimeConcrete](
		views.FormDateTimePicker, func(u *components.DateTimeConcrete) (templ.Component, error) {
			return viewComponents.NewDateTimePicker(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.TextAreaConcrete](
		views.FormTextArea, func(u *components.TextAreaConcrete) (templ.Component, error) {
			return viewComponents.NewTextArea(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*components.FileUploadConcrete](
		views.FormFileUpload, func(u *components.FileUploadConcrete) (templ.Component, error) {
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
