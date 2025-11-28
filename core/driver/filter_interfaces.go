package driver

import (
	"github.com/iridiumgo/iridium/core"
)

type IDriverFilter[T core.Model] interface {
	GetKey() string
	GetDriverName() string // "gorm", "array", "api", "all"
	GetQueryCallback() any
	UsingCustomQueryCallback() bool
}
