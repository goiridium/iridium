package typed

import (
	"github.com/iridiumgo/iridium/core"
)

func FilterViews[T core.Model]() {
	//bootstrap.RegisterNamedView[*filter.SwitchFilterConcrete[T]](
	//	views.TableSwitchFilter, func(u *filter.SwitchFilterConcrete[T]) (templ.Component, error) {
	//		return components.NewSwitch(u).Component(), nil
	//	},
	//)

	// TODO - make array query not hard coded
	//bootstrap.RegisterNamedView[*filter.TextFilterConcrete[T, drivers.ArrayQuery[T]]](
	//	views.TableInputFilter, func(u *filter.TextFilterConcrete[T, drivers.ArrayQuery[T]]) (templ.Component, error) {
	//		return filterView.NewInputFilter(u).Component(), nil
	//	},
	//)

	//bootstrap.RegisterNamedView[*filter.TabFilterConcrete[T]](
	//	views.TableTabsFilter, func(u *filter.TabFilterConcrete[T]) (templ.Component, error) {
	//		return filterView.NewTabFilter(u).Component(), nil
	//	},
	//)
	//
	//bootstrap.RegisterNamedView[*filter.DateFilterConcrete[T]](
	//	views.TableDateFilter, func(u *filter.DateFilterConcrete[T]) (templ.Component, error) {
	//		return filterView.NewDateFilter(u).Component(), nil
	//	},
	//)
}
