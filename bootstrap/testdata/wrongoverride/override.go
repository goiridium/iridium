// Package wrongoverride names three views with a type they don't render, so
// it doesn't compile.
package wrongoverride

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/field/fields"
)

func Override() {
	bootstrap.OverrideView(views.InputBlock, func(u *fields.InputConcrete) (templ.Component, error) { return templ.NopComponent, nil })
	bootstrap.RegisterNamedView(views.SelectBlock, func(u *fields.SelectConcrete) (templ.Component, error) { return templ.NopComponent, nil })
	_, _ = bootstrap.ViewFor[*fields.InputConcrete](views.InputBlock)
}
