package driver

import (
	"github.com/iridiumgo/iridium/core"
)

type IDriverFilter[T core.Model] interface {
	GetKey() string
	IsPinned() bool
	IsAboveTable() bool
	IsInFilterModal() bool
	GetDriverType() string // "gorm", "array", "api", "all"
	GetQueryCallback() any
}
