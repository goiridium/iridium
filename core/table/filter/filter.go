package filter

import (
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
)

type IFilters interface {
	GetField() field.IField
	IsPinned() bool
	IsAboveTable() bool
	GetDriverType() string // "gorm", "array", "api", "all"
}

// Gorm-specific filter
type IGormFilters interface {
	IFilters
	GetGormQuery() func(query *gorm.DB, ctx FilterQueryContext)
}

// Array-specific filter
type IArrayFilters[T any] interface {
	IFilters
	GetArrayQuery() func(data []T, ctx FilterQueryContext) []T
}

// API-specific filter
type IApiFilters interface {
	IFilters
	GetApiQuery() func(params map[string]string, ctx FilterQueryContext)
}

type FilterQueryContext struct {
	Name  string
	Value string
}

type UniversalFilter[T any] struct {
	Field          field.IField
	GormQueryFn    func(query *gorm.DB, ctx FilterQueryContext)
	ArrayQueryFn   func(data []T, ctx FilterQueryContext) []T
	ApiQueryFn     func(params map[string]string, ctx FilterQueryContext)
	PinnedBool     bool
	AboveTableBool bool
	DriverType     string // "gorm", "array", "api", "all"
}

func NewUniversalFilter[T any](name string) *UniversalFilter[T] {
	return &UniversalFilter[T]{
		Field:      components.NewInputConcrete(name),
		DriverType: "all",
	}
}

func (f *UniversalFilter[T]) GetField() field.IField {
	return f.Field
}

func (f *UniversalFilter[T]) GetDriverType() string {
	return f.DriverType
}

// Gorm query method
func (f *UniversalFilter[T]) GormQuery(fn func(query *gorm.DB, ctx FilterQueryContext)) *UniversalFilter[T] {
	f.GormQueryFn = fn
	return f
}

func (f *UniversalFilter[T]) GetGormQuery() func(query *gorm.DB, ctx FilterQueryContext) {
	return f.GormQueryFn
}

// Array query method
func (f *UniversalFilter[T]) ArrayQuery(fn func(data []T, ctx FilterQueryContext) []T) *UniversalFilter[T] {
	f.ArrayQueryFn = fn
	return f
}

func (f *UniversalFilter[T]) GetArrayQuery() func(data []T, ctx FilterQueryContext) []T {
	return f.ArrayQueryFn
}

// API query method
func (f *UniversalFilter[T]) ApiQuery(fn func(params map[string]string, ctx FilterQueryContext)) *UniversalFilter[T] {
	f.ApiQueryFn = fn
	return f
}

func (f *UniversalFilter[T]) GetApiQuery() func(params map[string]string, ctx FilterQueryContext) {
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
