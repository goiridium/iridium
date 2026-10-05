package table

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/filter"
)

// filterNames maps each filter's key to its label, for the active-filter
// chips. A filter without a label is left out and its chip shows the key.
func filterNames[T core.Model](filters []filter.ITableFilter[T]) map[string]string {
	names := make(map[string]string, len(filters))
	for _, tableFilter := range filters {
		labelled, ok := tableFilter.(interface{ GetLabel() string })
		if !ok {
			continue
		}
		if label := labelled.GetLabel(); label != "" {
			names[tableFilter.GetKey()] = label
		}
	}
	return names
}
