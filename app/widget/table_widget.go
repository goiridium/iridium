package widget

import (
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/bootstrap/defaults"
	"github.com/asosick/iridium/core/widget/resolvable"
)

func NewTableWidget() *resolvable.ResolvableTableWidget[models.User] {
	w := resolvable.NewResolvableTableWidget[models.User]("joe")
	defaults.RegisterWidgetResolvers[models.User]()
	defaults.RegisterWidgetViews[models.User]()
	return w

}
