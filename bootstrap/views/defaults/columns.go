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

	// bootstrap.RegisterNamedView[*components.IconColumnInstance](
	// 	views.IconColumn, func(u *components.IconColumnInstance) (templ.Component, error) {
	// 		return columns.NewIconColumn(*u).Component(), nil
	// 	},
	// )
	//
	// bootstrap.RegisterNamedView[*components.BadgeColumnInstance](
	// 	views.BadgeColumn, func(u *components.BadgeColumnInstance) (templ.Component, error) {
	// 		return columns.NewBadgeColumn(*u).Component(), nil
	// 	},
	// )
	//
	// bootstrap.RegisterNamedView[*components.ImageColumnInstance](
	// 	views.ImageColumn, func(u *components.ImageColumnInstance) (templ.Component, error) {
	// 		return columns.NewImageColumn(*u).Component(), nil
	// 	},
	// )
}
