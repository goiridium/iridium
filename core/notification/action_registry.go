package notification

import (
	"sync"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxNotification"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type registeredAction interface {
	IAction
	resolve(context.CustomContext, ActionInvocation, string, bool, string, string) (actions.IActionConcrete, error)
	registerRoutes(string, wrapper.IMux)
}

type registeredNotificationAction[T any] struct {
	definition *actions.ActionResolvable[*ctxNotification.Action[T], *ctxNotification.Action[T], any]
}

var notificationActions = struct {
	sync.RWMutex
	values map[string]registeredAction
}{values: make(map[string]registeredAction)}

// Register stores a fully configured definition and returns its type-erased
// handle for use with Invoke.
func Register[T any](definition *actions.ActionResolvable[*ctxNotification.Action[T], *ctxNotification.Action[T], any]) IAction {
	if definition == nil {
		panic("notification action cannot be nil")
	}
	if definition.CallbackFn == nil {
		panic("notification action requires a callback")
	}
	registered := &registeredNotificationAction[T]{definition: definition}
	notificationActions.Lock()
	defer notificationActions.Unlock()
	if _, exists := notificationActions.values[definition.GetName()]; exists {
		panic("notification action already registered: " + definition.GetName())
	}
	notificationActions.values[definition.GetName()] = registered
	return registered
}

// RegisterActionRoutes installs every globally registered notification action
// beneath the supplied panel-relative route prefix.
func RegisterActionRoutes(prefix string, mux wrapper.IMux) {
	notificationActions.RLock()
	registered := make([]registeredAction, 0, len(notificationActions.values))
	for _, action := range notificationActions.values {
		registered = append(registered, action)
	}
	notificationActions.RUnlock()
	for _, action := range registered {
		action.registerRoutes(prefix, mux)
	}
}

func lookupAction(key string) (registeredAction, bool) {
	notificationActions.RLock()
	defer notificationActions.RUnlock()
	action, ok := notificationActions.values[key]
	return action, ok
}

func (a *registeredNotificationAction[T]) registerRoutes(prefix string, mux wrapper.IMux) {
	carrier := a.definition.GetActionable().DeepCopy()
	carrier.Prefix(prefix)
	carrier.Execute(mux)
}
