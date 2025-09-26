package widgets

import (
	"github.com/iridiumgo/iridium/core/widget/table"
)

type TableWidget struct {
	table.TableWidgetInstance
}

func NewTableWidget(u table.TableWidgetInstance) *TableWidget {
	return &TableWidget{
		TableWidgetInstance: u,
	}
}
