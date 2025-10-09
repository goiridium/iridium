package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type BadgeColumnInstance struct {
	BadgeColumnConcrete
	ValueStr string
}

func NewBadgeColumnInstance(value string, columnDef *BadgeColumnConcrete) *BadgeColumnInstance {
	return &BadgeColumnInstance{
		BadgeColumnConcrete: *columnDef,
		ValueStr:            value,
	}
}

func (b *BadgeColumnInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.BadgeColumn, b)
}
