package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
)

type BadgeColumnConcrete struct {
	column.ColumConcrete
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	VariantStr     config.BadgeVariant
	CustomColorStr string
}

func (b *BadgeColumnConcrete) GetBadgeClasses() string {
	if b.VariantStr == "" {
		return string(config.BadgePrimary)
	}
	return string(b.VariantStr)
}

func (b *BadgeColumnConcrete) Component(value string) templ.Component {
	return bootstrap.MustResolveTypedView(
		views.BadgeColumn, &BadgeColumnInstance{
			BadgeColumnConcrete: *b,
			ValueStr:            value,
		},
	)
}
