package menu

import (
	"github.com/iridiumgo/iridium/core/action"
)

type MenuActionConcrete struct {
	Action          action.IActionConcrete
	SubActions      []action.IActionConcrete
	TopSeparator    bool
	BottomSeparator bool
}
