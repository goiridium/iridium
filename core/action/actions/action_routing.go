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

type IAction interface {
	IActionRoute
}

type ActionRoute struct {
	NameStr string
	SlugStr string
}

// DeepCopy creates a deep copy of ActionRoute.
func (a *ActionRoute) DeepCopy() *ActionRoute {
	if a == nil {
		return nil
	}
	return &ActionRoute{
		NameStr: a.NameStr,
		SlugStr: a.SlugStr,
	}
}

// ActionRouting defines the route and handler method to be registered for the current action.
// This is carried through the resolvable and concrete forms of an action, meaning you
// can register your action after its been resolved or before. Generally, you register
// your action prior to resolving it since it's info is static.
type ActionRouting[Context context.CustomContext] struct {
	ActionRoute
	CallbackFn func(ctx Context)
	CanFn      func(ctx Context) bool
}

func NewActionRouting[Context context.CustomContext](name string) *ActionRouting[Context] {
	slug := name
	if !strings.HasPrefix(name, "/") {
		slug = "/" + name
	}
	return &ActionRouting[Context]{
		ActionRoute: ActionRoute{
			NameStr: name,
			// TODO - slug was added here. Make sure this isn't break other things
			SlugStr: slug,
		},
		CallbackFn: nil,
		CanFn:      nil,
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

// DeepCopy creates a deep copy of ActionRouting[Context].
// It copies the ActionRoute by value and keeps the same CallbackFn reference.
func (a *ActionRouting[Context]) DeepCopy() *ActionRouting[Context] {
	if a == nil {
		return nil
	}

	return &ActionRouting[Context]{
		ActionRoute: *a.ActionRoute.DeepCopy(),
		CallbackFn:  a.CallbackFn,
		CanFn:       a.CanFn,
	}
}
