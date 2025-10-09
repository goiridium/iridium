package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/app/models"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/view/components/columns"
)

func columnViews() {
	bootstrap.RegisterNamedView[*components.TextColumnInstance[models.User]](
		views.TextColumn, func(u *components.TextColumnInstance[models.User]) (templ.Component, error) {
			return columns.NewConcreteTextColumn(*u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*components.IconColumnInstance[models.User]](
		views.IconColumn, func(u *components.IconColumnInstance[models.User]) (templ.Component, error) {
			return columns.NewIconColumn(*u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*components.BadgeColumnInstance[models.User]](
		views.BadgeColumn, func(u *components.BadgeColumnInstance[models.User]) (templ.Component, error) {
			return columns.NewBadgeColumn(*u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*components.ImageColumnInstance[models.User]](
		views.ImageColumn, func(u *components.ImageColumnInstance[models.User]) (templ.Component, error) {
			return columns.NewImageColumn(*u).Component(), nil
		},
	)
}
