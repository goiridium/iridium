package table

import (
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/view/components"
)

type BaseTable struct {
	Table components.Table
	Data  driver.ListQueryResult
}

func NewBaseTable(table components.Table, data driver.ListQueryResult) *BaseTable {
	return &BaseTable{
		Table: table,
		Data:  data,
	}
}
