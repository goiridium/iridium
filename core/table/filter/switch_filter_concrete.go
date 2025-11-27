package filter

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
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

func (swc *SwitchFilterConcrete[T]) ArrayQuery(fn func(data []T, ctx context.FilterQueryContext) []T) *SwitchFilterConcrete[T] {
	swc.ArrayQueryFn = fn
	return swc
}

func (swc *SwitchFilterConcrete[T]) ApiQuery(fn func(params map[string]string, ctx context.FilterQueryContext)) *SwitchFilterConcrete[T] {
	swc.ApiQueryFn = fn
	return swc
}

func (swc *SwitchFilterConcrete[T]) Component() templ.Component {
	swc.AttributesMap = map[string]any{
		":checked": "filters." + swc.Key + " || false",
		"@change":  "setFilter('" + swc.Key + "', $event.target.checked == true ? 'true' : '')",
	}

	return bootstrap.MustResolveTypedView(views.TableSwitchFilter, swc)
}
