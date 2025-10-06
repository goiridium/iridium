package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/view/components/columns"
)

func columnViews() {
	bootstrap.RegisterNamedView[*components.TextColumnConcrete](
		views.TextColumn, func(u *components.TextColumnConcrete) (templ.Component, error) {
			return columns.NewConcreteTextColumn(*u).Component("check view def"), nil
		},
	)

}
