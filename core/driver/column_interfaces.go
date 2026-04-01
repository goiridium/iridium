package driver

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

type IDriverCellColumn[T core.Model] interface {
	GetStateCallback() func(val string, ctx *ctxDriver.TableCell[T]) string
}

type IDriverColumn[T core.Model] interface {
	IDriverCellColumn[T]
	GetKey() string
	IsSearchable() bool
	IsSortable() bool

	// GetRelationshipName returns the name of the relationship this column
	// belongs to (e.g. "User", "Cars").  An empty string means the column
	// lives directly on the parent model and has no relationship context.
	// Drivers use this to decide which associations to preload.
	GetRelationshipName() string

	GetSearchQuery() any
	GetSortQuery() any
	UsingCustomSearchQuery() bool
	UsingCustomSortQuery() bool
}
