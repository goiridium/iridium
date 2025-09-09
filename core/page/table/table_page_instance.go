package table

import (
	page2 "github.com/asosick/iridium/core/page/panel"
	"github.com/asosick/iridium/core/table"
)

type TablePageInstance struct {
	page2.PanelPageConcrete
	Table table.TableInstance
}
