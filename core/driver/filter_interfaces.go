package driver

import (
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type IDriverFilter[T core.Model] interface {
	GetKey() string
	IsPinned() bool
	IsAboveTable() bool
	IsInFilterModal() bool
	GetDriverType() string // "gorm", "array", "api", "all"
}

// Gorm-specific filter
type IGormFilters[T core.Model] interface {
	IDriverFilter[T]
	GetGormQuery() func(query *gorm.DB, ctx context.FilterQueryContext)
}

// Array-specific filter
type IArrayFilters[T core.Model] interface {
	IDriverFilter[T]
	GetArrayQuery() func(data []T, ctx context.FilterQueryContext) []T
}

// API-specific filter
type IApiFilters[T core.Model] interface {
	IDriverFilter[T]
	GetApiQuery() func(params map[string]string, ctx context.FilterQueryContext)
}
