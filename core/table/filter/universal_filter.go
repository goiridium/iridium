package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/driver"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type UniversalFilter[T core.Model] struct {
	Key            string
	GormQueryFn    func(query *gorm.DB, ctx context.FilterQueryContext)
	ArrayQueryFn   func(data []T, ctx context.FilterQueryContext) []T
	ApiQueryFn     func(params map[string]string, ctx context.FilterQueryContext)
	PinnedBool     bool
	AboveTableBool bool
	InFilterModal  bool
	DriverType     string // "gorm", "array", "api", "all"
}

func NewUniversalFilter[T core.Model](name string) *UniversalFilter[T] {
	return &UniversalFilter[T]{
		Key:           name,
		DriverType:    "all",
		InFilterModal: true,
	}
}

func (f *UniversalFilter[T]) GetKey() string {
	return f.Key
}

func (f *UniversalFilter[T]) GetDriverType() string {
	return f.DriverType
}

// Gorm query method
func (f *UniversalFilter[T]) GormQuery(fn func(query *gorm.DB, ctx context.FilterQueryContext)) *UniversalFilter[T] {
	f.GormQueryFn = fn
	return f
}

func (f *UniversalFilter[T]) GetGormQuery() func(query *gorm.DB, ctx context.FilterQueryContext) {
	return f.GormQueryFn
}

// Array query method
func (f *UniversalFilter[T]) ArrayQuery(fn func(data []T, ctx context.FilterQueryContext) []T) *UniversalFilter[T] {
	f.ArrayQueryFn = fn
	return f
}

func (f *UniversalFilter[T]) GetArrayQuery() func(data []T, ctx context.FilterQueryContext) []T {
	return f.ArrayQueryFn
}

// API query method
func (f *UniversalFilter[T]) ApiQuery(fn func(params map[string]string, ctx context.FilterQueryContext)) *UniversalFilter[T] {
	f.ApiQueryFn = fn
	return f
}

func (f *UniversalFilter[T]) GetApiQuery() func(params map[string]string, ctx context.FilterQueryContext) {
	return f.ApiQueryFn
}

func (f *UniversalFilter[T]) Pinned() *UniversalFilter[T] {
	f.PinnedBool = true
	return f
}

func (f *UniversalFilter[T]) IsPinned() bool {
	return f.PinnedBool
}

func (f *UniversalFilter[T]) AboveTable() *UniversalFilter[T] {
	f.AboveTableBool = true
	return f
}

func (f *UniversalFilter[T]) IsAboveTable() bool {
	return f.AboveTableBool
}

func (f *UniversalFilter[T]) IsInFilterModal() bool {
	return f.InFilterModal
}

func (swc *UniversalFilter[T]) GetDriverFilter() driver.IDriverFilter[T] {
	return swc
}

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
