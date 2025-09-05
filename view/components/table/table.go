package table

import (
	"github.com/asosick/iridium/core/table"
)

type Table struct {
	table.TableInstance
}

func NewTable(u table.TableInstance) *Table {
	return &Table{
		TableInstance: u,
	}
}
