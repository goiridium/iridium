package actions

import (
	"net/http"

	"github.com/iridiumgo/iridium/network/wrapper"
)

// ActionRouting defines the route and handler method to be registered for the current action.
// This is carried through the resolvable and concrete forms of an action, meaning you
// can register your action after its been resolved or before. Generally, you register
// your action prior to resolving it since it's info is static.
type ActionRouting struct {
	SlugStr   string
	HandlerFn http.HandlerFunc
}

func (a *ActionRouting) Register(mux wrapper.IMux) {
	mux.HandleFunc(a.SlugStr, a.HandlerFn)
}
