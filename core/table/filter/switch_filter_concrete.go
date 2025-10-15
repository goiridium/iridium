package filter

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type SwitchFilterConcrete[T any] struct {
	UniversalFilter[T]
}

func NewSwitchFilterConcrete[T any](name string) *SwitchFilterConcrete[T] {
	return &SwitchFilterConcrete[T]{
		UniversalFilter: *NewUniversalFilter[T](name),
	}
}

func (swc *SwitchFilterConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableSwitchFilter, swc)
}
