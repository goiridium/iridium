package filter

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
)

type SwitchFilterConcrete[T core.Model] struct {
	UniversalFilter[T]
	LabelStr      string
	IsCheckbox    bool
	Disabled      bool
	AttributesMap templ.Attributes
}

func (swc *SwitchFilterConcrete[T]) GetId() string {
	return swc.Key
}

func (swc *SwitchFilterConcrete[T]) GetFormName() string {
	return swc.Key
}

func NewSwitchFilterConcrete[T core.Model](name string) *SwitchFilterConcrete[T] {
	return &SwitchFilterConcrete[T]{
		UniversalFilter: *NewUniversalFilter[T](name),
	}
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

func (swc *SwitchFilterConcrete[T]) AboveTable() *SwitchFilterConcrete[T] {
	swc.AboveTableBool = true
	return swc
}

func (swc *SwitchFilterConcrete[T]) GormQuery(fn func(query *gorm.DB, ctx context.FilterQueryContext)) *SwitchFilterConcrete[T] {
	swc.GormQueryFn = fn
	return swc
}

func (swc *SwitchFilterConcrete[T]) Component() templ.Component {
	swc.AttributesMap = map[string]any{
		":checked": "filters." + swc.Key + " || false",
		"@change":  "setFilter('" + swc.Key + "', $event.target.checked == true ? 'true' : '')",
	}

	return bootstrap.MustResolveTypedView(views.TableSwitchFilter, swc)
}
