package typed

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/filter"
	filterView "github.com/iridiumgo/iridium/view/core/table/filters"
)

func FilterViews[T core.Model]() {
	bootstrap.RegisterNamedView[*filter.TabFilterConcrete[T]](
		views.TableTabsFilter, func(u *filter.TabFilterConcrete[T]) (templ.Component, error) {
			return filterView.NewTabFilter(u).Component(), nil
		},
	)
}
