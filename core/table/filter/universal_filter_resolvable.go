package filter

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/table/filter/config"
)

// UniversalFilterResolvable is the resolvable counterpart of UniversalFilter. It
// carries the structural bits shared by every filter — key, driver query
// callback, and layout positions — which are configured at build time and
// copied through to the concrete filter at resolve time.
type UniversalFilterResolvable[T core.Model, Query any] struct {
	Key                          string
	QueryCallback                Query
	UsingCustomQueryCallbackBool bool
	PositionSet                  collections.Set[config.FilterPosition]
	DriverName                   string
	HideFromActiveFiltersBool    bool
}

func NewUniversalFilterResolvable[T core.Model, Query any](name string) *UniversalFilterResolvable[T, Query] {
	return &UniversalFilterResolvable[T, Query]{
		Key:         name,
		DriverName:  "all",
		PositionSet: collections.SetOf[config.FilterPosition](),
	}
}

func (f *UniversalFilterResolvable[T, Query]) GetKey() string {
	return f.Key
}

// Resolve produces the concrete UniversalFilter. The query callback and layout
// positions are structural and pass straight through.
func (f *UniversalFilterResolvable[T, Query]) Resolve() *UniversalFilter[T, Query] {
	return &UniversalFilter[T, Query]{
		Key:                          f.Key,
		QueryCallback:                f.QueryCallback,
		UsingCustomQueryCallbackBool: f.UsingCustomQueryCallbackBool,
		PositionSet:                  f.PositionSet,
		DriverName:                   f.DriverName,
		HideFromActiveFiltersBool:    f.HideFromActiveFiltersBool,
	}
}
