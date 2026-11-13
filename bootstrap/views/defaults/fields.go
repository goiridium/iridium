package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/internal/registry"
	viewComponents "github.com/goiridium/iridium/view/core/field/components"
)

func fieldViews() {

	registry.RegisterNamedView[*components.InputConcrete](
		views.FormInput, func(u *components.InputConcrete) (templ.Component, error) {
			return viewComponents.NewInput(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.SelectConcrete](
		views.FormSelect, func(u *components.SelectConcrete) (templ.Component, error) {
			return viewComponents.NewSelect(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.SelectNativeConcrete](
		views.FormSelectNative, func(u *components.SelectNativeConcrete) (templ.Component, error) {
			return viewComponents.NewSelectNative(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.SwitchConcrete](
		views.FormSwitch, func(u *components.SwitchConcrete) (templ.Component, error) {
			return viewComponents.NewSwitch(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.RadioConcrete](
		views.FormRadio, func(u *components.RadioConcrete) (templ.Component, error) {
			return viewComponents.NewRadio(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.RangeConcrete](
		views.FormRange, func(u *components.RangeConcrete) (templ.Component, error) {
			return viewComponents.NewRange(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.ColorConcrete](
		views.FormColor, func(u *components.ColorConcrete) (templ.Component, error) {
			return viewComponents.NewColor(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.TimeConcrete](
		views.FormTimePicker, func(u *components.TimeConcrete) (templ.Component, error) {
			return viewComponents.NewTimePicker(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.TextAreaConcrete](
		views.FormTextArea, func(u *components.TextAreaConcrete) (templ.Component, error) {
			return viewComponents.NewTextArea(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*components.FileUploadConcrete](
		views.FormFileUpload, func(u *components.FileUploadConcrete) (templ.Component, error) {
			return viewComponents.NewFileUpload(u).Component(), nil
		},
	)
}
