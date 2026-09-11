package filter

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/table/filter/config"
)

// UniversalFilter is the shared base embedded by every concrete table filter.
// It is not a usable filter on its own: only the concrete filter types
// (SelectFilterConcrete, TextFilterConcrete, ...) implement Component/Resolve.
// Prefer the filter constructors (TextFilter, SelectFilter, ...).
type UniversalFilter[T core.Model] struct {
	Key                       string
	PositionSet               collections.Set[config.FilterPosition]
	HideFromActiveFiltersBool bool
}

// NewUniversalFilter is the base constructor used by the concrete filter
// types. Prefer the filter constructors (TextFilter, SelectFilter, ...).
func NewUniversalFilter[T core.Model](name string) *UniversalFilter[T] {
	return &UniversalFilter[T]{
		Key:         name,
		PositionSet: collections.SetOf[config.FilterPosition](),
	}
}

func (f *UniversalFilter[T]) GetKey() string {
	return f.Key
}

func (f *UniversalFilter[T]) IsHiddenFromActiveFilters() bool {
	return f.HideFromActiveFiltersBool
}

func (f *UniversalFilter[T]) IsPinned() bool {
	return f.PositionSet.Contains(config.Pinned)
}

func (f *UniversalFilter[T]) IsAboveTable() bool {
	return f.PositionSet.Contains(config.AboveTable)
}

func (f *UniversalFilter[T]) IsInFilterModal() bool {
	// Default placement: a filter with no explicitly chosen position lives in
	// the filter modal. Without this a freshly-created filter (no Pinned/
	// AboveTable/InFilterModal call) would render nowhere and be unusable.
	if len(f.PositionSet) == 0 {
		return true
	}
	return f.PositionSet.Contains(config.Modal)
}

func (swc *UniversalFilter[T]) GetValueArr() []string {
	return []string{}
}
