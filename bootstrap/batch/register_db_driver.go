package batch

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components"
)

func RegisterTypesForDriver[T core.Model, SearchQuery any, SortQuery any, FilterQuery any]() {
	column.RegisterColumnResolvers[T, SearchQuery, SortQuery]()
	components.RegisterTextColumnResolvers[T, SearchQuery, SortQuery]()
	components.RegisterIconColumnResolvers[T, SearchQuery, SortQuery]()
	components.RegisterBadgeColumnResolvers[T, SearchQuery, SortQuery]()
	components.RegisterImageColumnResolvers[T, SearchQuery, SortQuery]()
	components.RegisterCustomColumnResolvers[T, SearchQuery, SortQuery]()
}
