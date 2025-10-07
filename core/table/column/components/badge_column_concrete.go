package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/column"
)

type BadgeColumnConcrete struct {
	column.ColumConcrete
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
}

func (b *BadgeColumnConcrete) Component(value string) templ.Component {
	return bootstrap.MustResolveTypedView(
		views.BadgeColumn, &BadgeColumnInstance{
			BadgeColumnConcrete: *b,
			ValueStr:            value,
		},
	)
}
