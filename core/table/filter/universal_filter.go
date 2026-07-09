package filter

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/table/filter/config"
)

type UniversalFilter[T core.Model, Query any] struct {
	Key                          string
	QueryCallback                Query
	UsingCustomQueryCallbackBool bool
	PositionSet                  collections.Set[config.FilterPosition]
	DriverName                   string
	HideFromActiveFiltersBool    bool
}

func NewUniversalFilter[T core.Model, Query any](name string) *UniversalFilter[T, Query] {
	return &UniversalFilter[T, Query]{
		Key:         name,
		DriverName:  "all",
		PositionSet: collections.SetOf[config.FilterPosition](),
	}
}

func (f *UniversalFilter[T, Query]) GetKey() string {
	return f.Key
}

func (f *UniversalFilter[T, Query]) GetDriverName() string {
	return f.DriverName
}

func (tfc *UniversalFilter[T, Query]) GetDriverFilter() driver.IDriverFilter[T] {
	return tfc
}

// Gorm query method
func (f *UniversalFilter[T, Query]) Query(query Query) {
	f.QueryCallback = query
}

func (f *UniversalFilter[T, Query]) GetQueryCallback() any {
	return f.QueryCallback
}

func (f *UniversalFilter[T, Query]) UsingCustomQueryCallback() bool {
	return f.UsingCustomQueryCallbackBool
}

func (f *UniversalFilter[T, Query]) IsHiddenFromActiveFilters() bool {
	return f.HideFromActiveFiltersBool
}

func (f *UniversalFilter[T, Query]) IsPinned() bool {
	return f.PositionSet.Contains(config.Pinned)
}

func (f *UniversalFilter[T, Query]) IsAboveTable() bool {
	return f.PositionSet.Contains(config.AboveTable)
}

func (f *UniversalFilter[T, Query]) IsInFilterModal() bool {
	// Default placement: a filter with no explicitly chosen position lives in
	// the filter modal. Without this a freshly-created filter (no Pinned/
	// AboveTable/InFilterModal call) would render nowhere and be unusable.
	if len(f.PositionSet) == 0 {
		return true
	}
	return f.PositionSet.Contains(config.Modal)
}

func (swc *UniversalFilter[T, Query]) GetValueArr() []string {
	return []string{}
}
