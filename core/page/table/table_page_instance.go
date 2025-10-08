package table

import (
	page2 "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table"
)

type TablePageInstance[T any] struct {
	page2.PanelPageConcrete
	Table table.TableInstance[T]
}
