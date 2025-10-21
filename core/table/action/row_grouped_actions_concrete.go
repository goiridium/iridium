package action

import (
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

type RowGroupedActionsConcrete struct {
	Menu    menu.MenuConcrete
	Trigger blocks.ButtonConcrete
}
