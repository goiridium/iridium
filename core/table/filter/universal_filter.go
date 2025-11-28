package filter

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver"
)

type UniversalFilter[T core.Model, Query any] struct {
	Key                          string
	QueryCallback                Query
	UsingCustomQueryCallbackBool bool
	PinnedBool                   bool
	AboveTableBool               bool
	InFilterModal                bool
	DriverName                   string
}

func NewUniversalFilter[T core.Model, Query any](name string) *UniversalFilter[T, Query] {
	return &UniversalFilter[T, Query]{
		Key:           name,
		DriverName:    "all",
		InFilterModal: true,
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

func (f *UniversalFilter[T, Query]) Pinned() *UniversalFilter[T, Query] {
	f.PinnedBool = true
	return f
}

func (f *UniversalFilter[T, Query]) IsPinned() bool {
	return f.PinnedBool
}

func (f *UniversalFilter[T, Query]) AboveTable() *UniversalFilter[T, Query] {
	f.AboveTableBool = true
	return f
}

func (f *UniversalFilter[T, Query]) IsAboveTable() bool {
	return f.AboveTableBool
}

func (f *UniversalFilter[T, Query]) IsInFilterModal() bool {
	return f.InFilterModal
}

func (swc *UniversalFilter[T, Query]) GetName() string {
	return swc.Key
}

func (swc *UniversalFilter[T, Query]) GetValueArr() []string {
	return []string{}
}
