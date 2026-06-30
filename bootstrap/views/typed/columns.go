package typed

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/view/core/table/columns"
)

func ColumnViews[T core.Model]() {
	bootstrap.RegisterNamedView[*components.TextColumnInstance[T]](
		views.TextColumn, func(u *components.TextColumnInstance[T]) (templ.Component, error) {
			return columns.NewConcreteTextColumn(*u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*components.IconColumnInstance[T]](
		views.IconColumn, func(u *components.IconColumnInstance[T]) (templ.Component, error) {
			return columns.NewIconColumn(*u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*components.BadgeColumnInstance[T]](
		views.BadgeColumn, func(u *components.BadgeColumnInstance[T]) (templ.Component, error) {
			return columns.NewBadgeColumn(*u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*components.ImageColumnInstance[T]](
		views.ImageColumn, func(u *components.ImageColumnInstance[T]) (templ.Component, error) {
			return columns.NewImageColumn(*u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*components.SelectColumnInstance[T]](
		views.SelectColumn, func(u *components.SelectColumnInstance[T]) (templ.Component, error) {
			return columns.NewSelectColumn(*u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*components.CustomColumnInstance[T]](
		views.CustomColumn, func(u *components.CustomColumnInstance[T]) (templ.Component, error) {
			return columns.NewCustomColumn(*u).Component(), nil
		},
	)
}
