package table

import (
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/table"
)

type BaseTable struct {
	Table table.Table
	Data  driver.ListQueryResult
}

func NewBaseTable(table table.Table, data driver.ListQueryResult) *BaseTable {
	return &BaseTable{
		Table: table,
		Data:  data,
	}
}
