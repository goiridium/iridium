package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
)

type BadgeColumnInstance[T core.Model] struct {
	column.ColumnInstance[T, any, any]
	BadgeColumnCellConcrete
}

func (b *BadgeColumnInstance[T]) GetBadgeClasses() string {
	if b.VariantStr == "" {
		return string(config.BadgePrimary)
	}
	return string(b.VariantStr)
}

func (b *BadgeColumnInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.BadgeColumn, b)
}
