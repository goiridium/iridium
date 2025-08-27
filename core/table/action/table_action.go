package action

// Simple constructor for basic actions (just request/writer)
// func NewAction(name string) *action.ResolvableAction[context.ActionContext] {
//	return action.NewResolvableAction[context.ActionContext](name)
// }
//
// // Simple constructor for record actions (includes model)
// func NewRecordAction[T any](name string) *action.ResolvableAction[context.RecordActionContext[T]] {
//	return action.NewResolvableAction[context.RecordActionContext[T]](name)
// }

// func NewViewAction[T any]() *action.ResolvableAction[T] {
//	return action.NewResolvableAction[T]("Joe").Label_("Joe").Handler(func(ctx *context.RecordActionContext[T]) {
//		notification.Notify(ctx.Writer, notification.Notification{
//			TitleStr:    "User Created",
//			TypeStr:     "info",
//			IconStr:     "AlarmCheck",
//			PositionStr: "bottom-right",
//		})
//	})
// }
//
// func NewEditAction() {
//
// }
//
// func NewDeleteAction() {
//
// }
