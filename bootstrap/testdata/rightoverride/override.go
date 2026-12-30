// Package rightoverride overrides views for the types their names have.
package rightoverride

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/table/column/columns"
)

type order struct{ ID uint }

// ownView is a view of the app's own.
const ownView = "app::view:badge"

type badge struct{ Text string }

// Override overrides views by name, with and without their type spelled out,
// for one model and for a view of the app's own.
func Override() templ.Component {
	bootstrap.OverrideView(views.InputBlock, func(u bfield.ITextInputBlock) (templ.Component, error) {
		if own, ok := bootstrap.ViewFor(views.InputBlock); ok {
			return own(u)
		}
		return templ.NopComponent, nil
	})
	bootstrap.OverrideView[*fields.InputConcrete](views.FormInput, func(u *fields.InputConcrete) (templ.Component, error) {
		own, _ := bootstrap.ViewFor[*fields.InputConcrete](views.FormInput)
		return own(u)
	})
	bootstrap.OverrideView(views.TextColumn, func(u *columns.TextColumnInstance[order]) (templ.Component, error) {
		own, _ := bootstrap.ViewFor[*columns.TextColumnInstance[order]](views.TextColumn)
		return own(u)
	})
	bootstrap.OverrideView(views.TextColumn, func(u *columns.TextCell) (templ.Component, error) { return templ.NopComponent, nil })
	bootstrap.RegisterNamedView(ownView, func(b *badge) (templ.Component, error) { return templ.Raw(b.Text), nil })
	return extend.MustResolveTypedView(ownView, &badge{Text: "new"})
}
