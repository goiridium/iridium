package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field/layout/repeater"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	layout2 "github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	viewLayout "github.com/goiridium/iridium/view/core/field/layout"
)

func layoutViews() {
	bootstrap.RegisterNamedView[*layout2.GridConcrete](
		views.Grid, func(u *layout2.GridConcrete) (templ.Component, error) {
			return viewLayout.NewGrid(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*layout2.CardConcrete](
		views.Card, func(u *layout2.CardConcrete) (templ.Component, error) {
			return viewLayout.NewCard(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*layout2.FieldSetConcrete](
		views.FieldSet, func(u *layout2.FieldSetConcrete) (templ.Component, error) {
			return viewLayout.NewFieldset(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*repeater.RepeaterConcrete](
		views.Repeater, func(u *repeater.RepeaterConcrete) (templ.Component, error) {
			return viewLayout.NewRepeater(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*repeater.RepeaterCardConcrete](
		views.RepeaterCard, func(u *repeater.RepeaterCardConcrete) (templ.Component, error) {
			return viewLayout.NewRepeaterCard(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*repeater.KeyValueConcrete](
		views.KeyValue, func(u *repeater.KeyValueConcrete) (templ.Component, error) {
			return viewLayout.NewKeyValue(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*tabs.TabContainerConcrete](
		views.TabContainer, func(u *tabs.TabContainerConcrete) (templ.Component, error) {
			return viewLayout.NewTabContainer(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*tabs.TabConcrete](
		views.Tab, func(u *tabs.TabConcrete) (templ.Component, error) {
			return viewLayout.NewTab(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*wizard.WizardConcrete](
		views.Wizard, func(u *wizard.WizardConcrete) (templ.Component, error) {
			return viewLayout.NewWizard(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*wizard.WizardStepConcrete](
		views.WizardStep, func(u *wizard.WizardStepConcrete) (templ.Component, error) {
			return viewLayout.NewWizardStep(u).Component(), nil
		},
	)
}
