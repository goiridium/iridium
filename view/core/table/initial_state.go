package table

import (
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/filters"
)

func knownFilterKeys(filters []filters.ITableFilterView) map[string]bool {
	keys := make(map[string]bool, len(filters))
	for _, tableFilter := range filters {
		keys[tableFilter.GetKey()] = true
	}
	return keys
}

// sortableColumnList lists the sortable columns' keys in column order, for the
// browser: a sort it restores from a saved state must name one of them.
func sortableColumnList(columns []column.IColumnHeader) []string {
	keys := make([]string, 0, len(columns))
	for _, tableColumn := range columns {
		if tableColumn.IsSortable() {
			keys = append(keys, tableColumn.GetKey())
		}
	}
	return keys
}

func sortableColumnKeys(columns []column.IColumnHeader) map[string]bool {
	keys := make(map[string]bool, len(columns))
	for _, tableColumn := range columns {
		if tableColumn.IsSortable() {
			keys[tableColumn.GetKey()] = true
		}
	}
	return keys
}
