package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field/layout/repeater"

	"github.com/goiridium/iridium/bootstrap/views"
	layout2 "github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	viewLayout "github.com/goiridium/iridium/view/core/field/layout"
)

func layoutViews() {
	register(
		views.Grid, func(u *layout2.GridConcrete) (templ.Component, error) {
			return viewLayout.NewGrid(u).Component(), nil
		},
	)
	register(
		views.Card, func(u *layout2.CardConcrete) (templ.Component, error) {
			return viewLayout.NewCard(u).Component(), nil
		},
	)
	register(
		views.FieldSet, func(u *layout2.FieldSetConcrete) (templ.Component, error) {
			return viewLayout.NewFieldset(u).Component(), nil
		},
	)
	register(
		views.Repeater, func(u *repeater.RepeaterConcrete) (templ.Component, error) {
			return viewLayout.NewRepeater(u).Component(), nil
		},
	)
	register(
		views.RepeaterCard, func(u *repeater.RepeaterCardConcrete) (templ.Component, error) {
			return viewLayout.NewRepeaterCard(u).Component(), nil
		},
	)
	register(
		views.KeyValue, func(u *repeater.KeyValueConcrete) (templ.Component, error) {
			return viewLayout.NewKeyValue(u).Component(), nil
		},
	)

	register(
		views.TabContainer, func(u *tabs.TabContainerConcrete) (templ.Component, error) {
			return viewLayout.NewTabContainer(u).Component(), nil
		},
	)
	register(
		views.Tab, func(u *tabs.TabConcrete) (templ.Component, error) {
			return viewLayout.NewTab(u).Component(), nil
		},
	)

	register(
		views.Wizard, func(u *wizard.WizardConcrete) (templ.Component, error) {
			return viewLayout.NewWizard(u).Component(), nil
		},
	)
	register(
		views.WizardStep, func(u *wizard.WizardStepConcrete) (templ.Component, error) {
			return viewLayout.NewWizardStep(u).Component(), nil
		},
	)
}
