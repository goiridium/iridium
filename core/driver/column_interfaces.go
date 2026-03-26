package driver

import (
	"github.com/iridiumgo/iridium/core"
)

type IDriverColumn[T core.Model] interface {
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
