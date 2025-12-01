package batch

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
	components2 "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/filter"
	filterView "github.com/iridiumgo/iridium/view/core/table/filters"
)

func RegisterTypesForDriver[T core.Model, SearchQuery any, SortQuery any, FilterQuery any]() {
	column.RegisterColumnResolvers[T, SearchQuery, SortQuery]()
	components2.RegisterTextColumnResolvers[T, SearchQuery, SortQuery]()
	components2.RegisterIconColumnResolvers[T, SearchQuery, SortQuery]()
	components2.RegisterBadgeColumnResolvers[T, SearchQuery, SortQuery]()
	components2.RegisterImageColumnResolvers[T, SearchQuery, SortQuery]()
	components2.RegisterCustomColumnResolvers[T, SearchQuery, SortQuery]()

	bootstrap.RegisterNamedView[*filter.TextFilterConcrete[T, FilterQuery]](
		views.TableInputFilter, func(u *filter.TextFilterConcrete[T, FilterQuery]) (templ.Component, error) {
			return filterView.NewInputFilter(u).Component(), nil
		},
	)

}
