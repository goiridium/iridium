package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IconColumnConcrete struct {
	column.ColumConcrete
	IconObj *icon.Icon
}

func (i IconColumnConcrete) Component(value string) templ.Component {
	return bootstrap.MustResolveTypedView(
		views.IconColumn, &IconColumnInstance{
			IconColumnConcrete: i,
			ValueStr:           value,
		},
	)
}
