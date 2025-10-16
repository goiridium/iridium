package driver

import (
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/context"
)

type IDriverFilter[T any] interface {
	GetKey() string
	IsPinned() bool
	IsAboveTable() bool
	IsInFilterModal() bool
	GetDriverType() string // "gorm", "array", "api", "all"
}

// Gorm-specific filter
type IGormFilters[T any] interface {
	IDriverFilter[T]
	GetGormQuery() func(query *gorm.DB, ctx context.FilterQueryContext)
}

// Array-specific filter
type IArrayFilters[T any] interface {
	IDriverFilter[T]
	GetArrayQuery() func(data []T, ctx context.FilterQueryContext) []T
}

// API-specific filter
type IApiFilters[T any] interface {
	IDriverFilter[T]
	GetApiQuery() func(params map[string]string, ctx context.FilterQueryContext)
}
