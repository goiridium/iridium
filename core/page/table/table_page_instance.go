package table

import (
	page2 "github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/table"
)

type TablePageInstance struct {
	page2.ConcretePanelPage
	Table table.InstanceTable
}
