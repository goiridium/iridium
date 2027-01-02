package notification

import (
	"errors"
	"net/http"
	"sync"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/wrapper"
)

type registeredAction interface {
	IAction
	resolve(ctxbase.CustomContext, ActionInvocation, string, bool, string, string) (actions.IActionConcrete, error)
	execute(http.ResponseWriter, *http.Request)
}

type registeredNotificationAction[T any] struct {
	definition *actions.ActionResolvable[*ctxnotification.Action[T], *ctxnotification.Action[T], any]
}

var notificationActions = struct {
	sync.RWMutex
	values map[string]registeredAction
}{values: make(map[string]registeredAction)}

// Register stores a fully configured definition and returns its type-erased
// handle for use with Invoke.
func Register[T any](definition *actions.ActionResolvable[*ctxnotification.Action[T], *ctxnotification.Action[T], any]) IAction {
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
			i18n.Error(r.Context(), w, "errors.notification_not_found", http.StatusNotFound)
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
	r = callbackerr.Request(r)
	tracked := &notificationActionResponseWriter{ResponseWriter: w}
	ctx, err := notificationActionContextFromRequest[T](tracked, r, a.definition.GetName())
	if errors.Is(err, errNotificationActionExpired) {
		i18n.Error(r.Context(), tracked, "errors.notification_action_expired", http.StatusGone)
		return
	}
	if err != nil {
		i18n.Error(r.Context(), tracked, "errors.notification_not_found", http.StatusNotFound)
		return
	}
	// Authorize, and the button's Hidden and Disabled: a disabled button
	// still carries the action's URL.
	access, err := a.definition.Access(ctx)
	if err != nil {
		// An Authorize, HiddenFn or DisabledFn that failed is answered
		// with its error.
		report.Failed(r, "notification action access", err)
		i18n.Error(ctx, tracked, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
		return
	}
	if !access.Allowed {
		access.Refuse(tracked, r)
		return
	}
	if err := a.definition.CallbackFn(ctx); err != nil {
		report.Failed(r, "notification action callback", err)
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
