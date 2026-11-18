package filters

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/table/filters/config"
)

// UniversalFilterResolvable is the resolvable counterpart of UniversalFilter. It
// carries the structural bits shared by every filter — key, driver query
// callback, and layout positions — which are configured at build time and
// copied through to the concrete filter at resolve time.
type UniversalFilterResolvable[T core.Model] struct {
	Key                       string
	PositionSet               collections.Set[config.FilterPosition]
	HideFromActiveFiltersBool bool
}

func NewUniversalFilterResolvable[T core.Model](name string) *UniversalFilterResolvable[T] {
	return &UniversalFilterResolvable[T]{
		Key:         name,
		PositionSet: collections.SetOf[config.FilterPosition](),
	}
}

func (f *UniversalFilterResolvable[T]) GetKey() string {
	return f.Key
}

// Resolve produces the concrete UniversalFilter. The query callback and layout
// positions are structural and pass straight through.
func (f *UniversalFilterResolvable[T]) Resolve() *UniversalFilter[T] {
	return &UniversalFilter[T]{
		Key:                       f.Key,
		PositionSet:               f.PositionSet,
		HideFromActiveFiltersBool: f.HideFromActiveFiltersBool,
	}
}
