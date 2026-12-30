package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/field/fields"
	viewComponents "github.com/goiridium/iridium/view/core/field/components"
)

func fieldViews() {

	register(
		views.FormInput, func(u *fields.InputConcrete) (templ.Component, error) {
			return viewComponents.NewInput(u).Component(), nil
		},
	)
	register(
		views.FormSelect, func(u *fields.SelectConcrete) (templ.Component, error) {
			return viewComponents.NewSelect(u).Component(), nil
		},
	)
	register(
		views.FormSelectNative, func(u *fields.SelectNativeConcrete) (templ.Component, error) {
			return viewComponents.NewSelectNative(u).Component(), nil
		},
	)
	register(
		views.FormSwitch, func(u *fields.SwitchConcrete) (templ.Component, error) {
			return viewComponents.NewSwitch(u).Component(), nil
		},
	)
	register(
		views.FormRadio, func(u *fields.RadioConcrete) (templ.Component, error) {
			return viewComponents.NewRadio(u).Component(), nil
		},
	)
	register(
		views.FormRange, func(u *fields.RangeConcrete) (templ.Component, error) {
			return viewComponents.NewRange(u).Component(), nil
		},
	)
	register(
		views.FormColor, func(u *fields.ColorConcrete) (templ.Component, error) {
			return viewComponents.NewColor(u).Component(), nil
		},
	)
	register(
		views.FormTimePicker, func(u *fields.TimeConcrete) (templ.Component, error) {
			return viewComponents.NewTimePicker(u).Component(), nil
		},
	)
	register(
		views.FormTextArea, func(u *fields.TextAreaConcrete) (templ.Component, error) {
			return viewComponents.NewTextArea(u).Component(), nil
		},
	)
	register(
		views.FormFileUpload, func(u *fields.FileUploadConcrete) (templ.Component, error) {
			return viewComponents.NewFileUpload(u).Component(), nil
		},
	)
}
