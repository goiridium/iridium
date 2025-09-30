package traits

import "net/http"

type IActionableTrait[T any] interface {
	GetActions() []Action[T]
}

type Action[T any] struct {
	RouteName string
	Callback  http.HandlerFunc
}

type Actionable[T any] struct {
	Actions []Action[T]
}

func NewActionable[T any]() Actionable[T] {
	return Actionable[T]{
		Actions: make([]Action[T], 0),
	}
}

func (a *Actionable[T]) GetActions() []Action[T] {
	return a.Actions
}

func (a *Actionable[T]) AddAction(action Action[T]) *Actionable[T] {
	a.Actions = append(a.Actions, action)
	return a
}

func (a *Actionable[T]) ClearActions() {
	a.Actions = make([]Action[T], 0)
}
