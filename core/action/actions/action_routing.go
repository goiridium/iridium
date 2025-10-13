package actions

import (
	"net/http"
	"strings"

	"github.com/iridiumgo/iridium/network/wrapper"
)

type IAction interface {
	GetSlug() string
	GetPostPath(vars ...string) string
	Register(wrapper.IMux)
}

// ActionRouting defines the route and handler method to be registered for the current action.
// This is carried through the resolvable and concrete forms of an action, meaning you
// can register your action after its been resolved or before. Generally, you register
// your action prior to resolving it since it's info is static.
type ActionRouting struct {
	SlugStr    string
	CallbackFn func(ctx Context)
	HandlerFn  http.HandlerFunc
}

func (a *ActionRouting) GetSlug() string {
	return a.SlugStr
}

func (a *ActionRouting) GetPostPath(vars ...string) string {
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

func (a *ActionRouting) Register(mux wrapper.IMux) {
	mux.HandleFunc(a.SlugStr, a.HandlerFn)
}
