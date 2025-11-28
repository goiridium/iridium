package driver

import (
	"github.com/iridiumgo/iridium/core"
)

type IDriverColumn[T core.Model] interface {
	GetKey() string
	IsSearchable() bool
	IsSortable() bool

	GetSearchQuery() any
	GetSortQuery() any
	UsingCustomSearchQuery() bool
	UsingCustomSortQuery() bool
}
