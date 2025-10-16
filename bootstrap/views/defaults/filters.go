package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/app/models"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/view/components/fields"
	filterView "github.com/iridiumgo/iridium/view/components/table/filters"
)

func filterViews() {
	bootstrap.RegisterNamedView[*filter.SwitchFilterConcrete[models.User]](
		views.TableSwitchFilter, func(u *filter.SwitchFilterConcrete[models.User]) (templ.Component, error) {
			return fields.NewSwitch(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*filter.TextFilterConcrete[models.User]](
		views.TableInputFilter, func(u *filter.TextFilterConcrete[models.User]) (templ.Component, error) {
			return filterView.NewInputFilter(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*filter.TabFilterConcrete[models.User]](
		views.TableTabsFilter, func(u *filter.TabFilterConcrete[models.User]) (templ.Component, error) {
			return filterView.NewTabFilter(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*filter.DateFilterConcrete[models.User]](
		views.TableDateFilter, func(u *filter.DateFilterConcrete[models.User]) (templ.Component, error) {
			return filterView.NewDateFilter(u).Component(), nil
		},
	)
}
