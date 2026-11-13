package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/internal/registry"
	viewComponents "github.com/goiridium/iridium/view/core/field/components"
)

func fieldViews() {

	registry.RegisterNamedView[*fields.InputConcrete](
		views.FormInput, func(u *fields.InputConcrete) (templ.Component, error) {
			return viewComponents.NewInput(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.SelectConcrete](
		views.FormSelect, func(u *fields.SelectConcrete) (templ.Component, error) {
			return viewComponents.NewSelect(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.SelectNativeConcrete](
		views.FormSelectNative, func(u *fields.SelectNativeConcrete) (templ.Component, error) {
			return viewComponents.NewSelectNative(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.SwitchConcrete](
		views.FormSwitch, func(u *fields.SwitchConcrete) (templ.Component, error) {
			return viewComponents.NewSwitch(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.RadioConcrete](
		views.FormRadio, func(u *fields.RadioConcrete) (templ.Component, error) {
			return viewComponents.NewRadio(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.RangeConcrete](
		views.FormRange, func(u *fields.RangeConcrete) (templ.Component, error) {
			return viewComponents.NewRange(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.ColorConcrete](
		views.FormColor, func(u *fields.ColorConcrete) (templ.Component, error) {
			return viewComponents.NewColor(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.TimeConcrete](
		views.FormTimePicker, func(u *fields.TimeConcrete) (templ.Component, error) {
			return viewComponents.NewTimePicker(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.TextAreaConcrete](
		views.FormTextArea, func(u *fields.TextAreaConcrete) (templ.Component, error) {
			return viewComponents.NewTextArea(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*fields.FileUploadConcrete](
		views.FormFileUpload, func(u *fields.FileUploadConcrete) (templ.Component, error) {
			return viewComponents.NewFileUpload(u).Component(), nil
		},
	)
}
