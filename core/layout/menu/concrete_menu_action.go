package menu

import (
	"github.com/asosick/iridium/core/action"
)

type ConcreteMenuAction struct {
	Action     action.IConcreteAction
	SubActions []action.IConcreteAction
}
