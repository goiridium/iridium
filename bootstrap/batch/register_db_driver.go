package batch

import (
	"github.com/iridiumgo/iridium/bootstrap/views/typed"
	"github.com/iridiumgo/iridium/core"
)

func RegisterTypesForDriver[T core.Model, SearchQuery any, SortQuery any, FilterQuery any]() {
	// Tab filter view is generic over the driver's FilterQuery - the
	// driver supplies it here so `typed` doesn't need to import driver
	// packages and create an import cycle.
	typed.TabFilterViews[T, FilterQuery]()
}
