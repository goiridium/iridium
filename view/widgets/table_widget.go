package widgets

import (
	"github.com/asosick/iridium/core/widget/concrete"
)

type TableWidget struct {
	concrete.TableWidgetInstance
}

func NewTableWidget(u concrete.TableWidgetInstance) *TableWidget {
	return &TableWidget{
		TableWidgetInstance: u,
	}
}
