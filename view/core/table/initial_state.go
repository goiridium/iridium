package table

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
)

func knownFilterKeys[T core.Model](filters []filter.ITableFilter[T]) map[string]bool {
	keys := make(map[string]bool, len(filters))
	for _, tableFilter := range filters {
		keys[tableFilter.GetKey()] = true
	}
	return keys
}

func sortableColumnKeys[T core.Model](columns []column.IColumnConcrete[T]) map[string]bool {
	keys := make(map[string]bool, len(columns))
	for _, tableColumn := range columns {
		if tableColumn.IsSortable() {
			keys[tableColumn.GetKey()] = true
		}
	}
	return keys
}
