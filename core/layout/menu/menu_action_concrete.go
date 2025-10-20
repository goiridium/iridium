package menu

import "github.com/iridiumgo/iridium/core/action/actions"

type MenuActionConcrete struct {
	Action          actions.ActionConcrete
	TopSeparator    bool
	BottomSeparator bool
}
