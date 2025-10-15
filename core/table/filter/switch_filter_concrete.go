package filter

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/driver"
)

type SwitchFilterConcrete[T any] struct {
	UniversalFilter[T]
	LabelStr      string
	IsCheckbox    bool
	Disabled      bool
	AttributesMap templ.Attributes
}

// Local

func (swc *SwitchFilterConcrete[T]) GetName() string {
	return swc.Key
}

func (swc *SwitchFilterConcrete[T]) GetLabel() string {
	return swc.LabelStr
}

func (swc *SwitchFilterConcrete[T]) GetValueArr() []string {
	return []string{}
}

func (swc *SwitchFilterConcrete[T]) IsCheckBox() bool {
	return swc.IsCheckbox
}

func (swc *SwitchFilterConcrete[T]) IsDisabled() bool {
	return swc.Disabled
}

func (swc *SwitchFilterConcrete[T]) GetAttributes() templ.Attributes {
	return swc.AttributesMap
}

func (swc *SwitchFilterConcrete[T]) GetDriverFilter() driver.IDriverFilter[T] {
	return &swc.UniversalFilter
}

// Inherited
func (swc *SwitchFilterConcrete[T]) Pinned() *SwitchFilterConcrete[T] {
	swc.PinnedBool = true
	return swc
}

func NewSwitchFilterConcrete[T any](name string) *SwitchFilterConcrete[T] {
	return &SwitchFilterConcrete[T]{
		UniversalFilter: *NewUniversalFilter[T](name),
	}
}

func (swc *SwitchFilterConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableSwitchFilter, swc)
}
