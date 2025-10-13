package action

import (
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
)

type RowActionResolvable[T any] struct {
	actions.ActionResolvable[*context.TableRowActionContext[T]]
	Driver driver.IDriver[T]
}
