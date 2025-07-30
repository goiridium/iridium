package context

import "net/http"

type ConcreteActionContext IActionContext[ActionContext]

type IActionContext[T any] interface {
	Resolve(w http.ResponseWriter, r *http.Request) T
}

func Resolve[T any](w http.ResponseWriter, r *http.Request) ActionContext {

}
