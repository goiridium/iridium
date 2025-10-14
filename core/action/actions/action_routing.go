package actions

import (
	"strings"

	"github.com/iridiumgo/iridium/core/context"
)

type IAction[Context context.CustomContext] interface {
	GetName() string
	ISetSlug(slug string)
	GetSlug() string
	GetPostPath(vars ...string) string
	GetCallbackFn() func(ctx Context)
}

// ActionRouting defines the route and handler method to be registered for the current action.
// This is carried through the resolvable and concrete forms of an action, meaning you
// can register your action after its been resolved or before. Generally, you register
// your action prior to resolving it since it's info is static.
type ActionRouting[Context context.CustomContext] struct {
	NameStr    string
	SlugStr    string
	CallbackFn func(ctx Context)
}

func (a *ActionRouting[Context]) ISetSlug(value string) {
	a.SlugStr = value
}

func (a *ActionRouting[Context]) GetName() string {
	return a.NameStr
}

func (a *ActionRouting[Context]) GetSlug() string {
	return a.SlugStr
}

func (a *ActionRouting[Context]) GetPostPath(vars ...string) string {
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
