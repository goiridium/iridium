package actions

import (
	"strings"

	"github.com/iridiumgo/iridium/core/context"
)

type IActionRoute interface {
	GetName() string
	ISetSlug(slug string)
	GetSlug() string
	GetPostPath(vars ...string) string
}

type IAction[Context context.CustomContext] interface {
	IActionRoute
	GetCallbackFn() func(ctx Context)
}

type ActionRoute struct {
	NameStr string
	SlugStr string
}

// ActionRouting defines the route and handler method to be registered for the current action.
// This is carried through the resolvable and concrete forms of an action, meaning you
// can register your action after its been resolved or before. Generally, you register
// your action prior to resolving it since it's info is static.
type ActionRouting[Context context.CustomContext] struct {
	ActionRoute
	CallbackFn func(ctx Context)
}

func NewActionRouting[Context context.CustomContext](name string) *ActionRouting[Context] {
	return &ActionRouting[Context]{
		ActionRoute: ActionRoute{
			NameStr: name,
		},
		CallbackFn: func(ctx Context) {},
	}
}

func (a *ActionRoute) ISetSlug(value string) {
	a.SlugStr = value
}

func (a *ActionRoute) GetName() string {
	return a.NameStr
}

func (a *ActionRoute) GetSlug() string {
	return a.SlugStr
}

func (a *ActionRoute) GetPostPath(vars ...string) string {
	path := a.SlugStr
	varIndex := 0

	for varIndex < len(vars) {
		start := strings.Index(path, "{")
		if start == -1 {
			break
		}
		end := strings.Index(path[start:], "}")
		if end == -1 {
			break
		}
		end += start

		path = path[:start] + vars[varIndex] + path[end+1:]
		varIndex++
	}

	return path
}

func (a *ActionRouting[Context]) GetCallbackFn() func(ctx Context) {
	return a.CallbackFn
}
