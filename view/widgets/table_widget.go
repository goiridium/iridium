package widgets

import (
	"github.com/asosick/iridium/core/widget/resolvable"
)

type TableWidget struct {
	resolvable.TableWidgetInstance
}

func NewTableWidget(u resolvable.TableWidgetInstance) *TableWidget {
	return &TableWidget{
		TableWidgetInstance: u,
	}
}
