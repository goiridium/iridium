package actions

import (
	"strings"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/context"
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
type ActionRouting[Context context.CustomContext] struct {
	SlugStr    string
	CallbackFn func(ctx context.CustomContext)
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

func (a *ActionRouting[Context]) Register(mux wrapper.IMux) {
	bootstrap.RegisterAction[*ActionRouting[Context], Context](a.GetSlug(), a.CallbackFn)
}
