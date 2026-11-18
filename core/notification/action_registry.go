package notification

import (
	"net/http"
	"sync"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxNotification"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/wrapper"
)

type registeredAction interface {
	IAction
	resolve(ctxBase.CustomContext, ActionInvocation, string, bool, string, string) (actions.IActionConcrete, error)
	execute(http.ResponseWriter, *http.Request)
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

// RegisterActionRoutes installs one panel-scoped dispatcher. Actions are looked
// up when requested, so panels do not depend on action registration order.
func RegisterActionRoutes(mux wrapper.IMux) {
	route := notificationActionRoute("{key}")
	mux.HandleFunc(http.MethodPost+" "+route, func(w http.ResponseWriter, r *http.Request) {
		action, ok := lookupAction(r.PathValue("key"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		action.execute(w, r)
	})
}

func lookupAction(key string) (registeredAction, bool) {
	notificationActions.RLock()
	defer notificationActions.RUnlock()
	action, ok := notificationActions.values[key]
	return action, ok
}

type notificationActionResponseWriter struct {
	http.ResponseWriter
	written bool
}

func (w *notificationActionResponseWriter) WriteHeader(status int) {
	w.written = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *notificationActionResponseWriter) Write(body []byte) (int, error) {
	w.written = true
	return w.ResponseWriter.Write(body)
}

func (a *registeredNotificationAction[T]) execute(w http.ResponseWriter, r *http.Request) {
	tracked := &notificationActionResponseWriter{ResponseWriter: w}
	ctx, err := notificationActionContextFromRequest[T](tracked, r, a.definition.GetName())
	if err != nil {
		http.NotFound(tracked, r)
		return
	}
	// Can, and the button's Hidden and Disabled: a disabled button still
	// carries the action's URL.
	if a.definition.Refuses(ctx) {
		i18n.Error(ctx, tracked, "errors.forbidden", http.StatusForbidden)
		return
	}
	if err := a.definition.CallbackFn(ctx); err != nil {
		logger.Error("notification action callback failed: %v", err)
		if !tracked.written {
			i18n.Error(ctx, tracked, "errors.internal", http.StatusInternalServerError)
		}
		return
	}
	if !tracked.written {
		tracked.Header().Set("Content-Type", "text/plain; charset=utf-8")
		tracked.WriteHeader(http.StatusOK)
	}
}
