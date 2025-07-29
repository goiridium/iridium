package action

import (
	"iridium/core/action"
	"iridium/core/context"
	"iridium/core/notification"
)

type TableAction[T any] struct {
	action.ResolvableAction[T]
}

func NewViewAction[T any]() *action.ResolvableAction[T] {
	return action.NewResolvableAction[T]("Joe").SetLabel("Joe").SetHandler(func(ctx *context.RecordActionContext[T]) {
		notification.Notify(ctx.Writer, notification.Notification{
			Title:    "User Created",
			Type:     "info",
			Icon:     "AlarmCheck",
			Position: "bottom-right",
		})
	})
}

func NewEditAction() {

}

func NewDeleteAction() {

}
