package typed

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/widget/table"
	viewWidgets "github.com/iridiumgo/iridium/view/core/widgets"
)

func TableWidgetViews[T core.Model]() {
	bootstrap.RegisterNamedView[*table.TableWidgetInstance[T]](
		views.TableWidget, func(u *table.TableWidgetInstance[T]) (templ.Component, error) {
			return viewWidgets.NewTableWidget(u).Component(), nil
		},
	)
}
