package panel

import "github.com/iridiumgo/iridium/core/page/new/table"

type PanelTablePage[T any] struct {
	PanelPageResolvable
	table.TablePageResolvable[T]
}
