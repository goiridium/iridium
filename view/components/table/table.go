package table

import (
	"github.com/asosick/iridium/core/table"
)

type BaseTable struct {
	table.InstanceTable
}

func NewBaseTable(u table.InstanceTable) *BaseTable {
	return &BaseTable{
		InstanceTable: u,
	}
}
