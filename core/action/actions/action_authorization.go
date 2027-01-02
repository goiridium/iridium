package actions

import (
	"net/http"
	"slices"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/logger"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
)

// access is the action's answer to a request: a submenu trigger's, then its
// own Authorize check's, then a 403 when the button is hidden or disabled
// for it, since HiddenFn and DisabledFn may depend on the user or the
// record. An Authorize check that returns an error fails the request, and
// denies it: tools.Call answers it with the zero Response. A HiddenFn or
// DisabledFn that failed the request leaves only a zero value, which would
// allow it: the request is denied. Either way the route answers with the
// callback's error (refuse). An action of a row's menu is denied as well while
// the button that opens the menu is disabled.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) access(ctx RoutingContext) auth.Response {
	if mar.parentAccess != nil {
		if access := mar.parentAccess(ctx); !access.Allowed {
			return access
		}
	}
	if mar.AuthorizeFn != nil {
		if access := tools.Call(ctx, "Authorize", mar.AuthorizeFn); !access.Allowed {
			return access
		}
	}
	switches := mar.offSwitches()
	if !slices.ContainsFunc(switches, resolvesPerRequest) {
		return auth.AllowIf(!slices.ContainsFunc(switches, isStaticallyTrue))
	}
	buttonCtx, ok := buttonContextFor[RoutingContext, ButtonContext, T](ctx)
	if !ok {
		logger.Error("action %q: cannot build its button context to check Hidden and Disabled, refusing the request", mar.GetName())
		return auth.Deny("")
	}
	isTrue := func(setting *tools.Resolvable[ButtonContext, bool]) bool { return setting.Get(buttonCtx) }
	return auth.AllowIf(!slices.ContainsFunc(switches, isTrue) && !tools.CallbackSkipped(buttonCtx))
}

// offSwitches are the settings that deny the action's requests while one of
// them is true: its button's Hidden and Disabled, and the Disabled of the
// button that opens the row menu it is in.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) offSwitches() []*tools.Resolvable[ButtonContext, bool] {
	switches := []*tools.Resolvable[ButtonContext, bool]{&mar.ButtonObj.HiddenBool, &mar.ButtonObj.DisabledBool}
	if mar.menuDisabled != nil {
		switches = append(switches, mar.menuDisabled)
	}
	return switches
}

// refuse answers a request access denied: with the error of a callback that
// failed deciding it (a HiddenFn), or else with the denial.
func refuse(w http.ResponseWriter, r *http.Request, access auth.Response) {
	if answerFailure(w, r, "action access") {
		return
	}
	access.Refuse(w, r)
}

// answerFailure answers r with the error of a builder callback that failed it,
// if one did, and reports whether it did.
func answerFailure(w http.ResponseWriter, r *http.Request, what string) bool {
	err := callbackerr.Err(r.Context())
	if err == nil {
		return false
	}
	report.Failed(r, what, err)
	coreNet.DropHandlerHeaders(w.Header())
	i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
	return true
}

// Access is the action's answer to a request: its Authorize check,
// denied also when its button is hidden or disabled for it. The routes an
// action registers check it before the callback runs; a route that runs the
// callback itself, such as a notification action's, must check it too, and
// answer an error with the error and a denial with its Refuse. The error is
// that of a callback that failed deciding it (Authorize, HiddenFn,
// DisabledFn), or one that failed the request before; the Response then
// denies. ctx's request must record callback errors (callbackerr.Request).
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Access(ctx RoutingContext) (auth.Response, error) {
	access := mar.access(ctx)
	if err := callbackerr.Err(ctxbase.RequestContext(ctx)); err != nil {
		return auth.Response{}, err
	}
	return access, nil
}

// refusesButton reports whether Authorize denies the request the button
// would make, judged with the context the button renders with. That is the
// context the action's route runs with for every action but a bulk one,
// whose check needs the selected records: a bulk action's button is always
// shown, and its route refuses. A check that panics without what only its
// route has (the posted form, a route value) counts as a denial, logged. A
// check that returns an error hides the button and fails the request that
// renders it, as a HiddenFn's error does.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) refusesButton(ctx ButtonContext) (refused bool) {
	if mar.AuthorizeFn == nil {
		return false
	}
	routingCtx, ok := any(ctx).(RoutingContext)
	if !ok {
		return false
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			logger.Error("action %q: Authorize panicked checking its button, hiding it: %v", mar.GetName(), recovered)
			refused = true
		}
	}()
	return !tools.Call(routingCtx, "Authorize", mar.AuthorizeFn).Allowed
}

// needsRequestCheck reports whether refuses has to look at the request, as
// opposed to settings that are the same for every request.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) needsRequestCheck() bool {
	return mar.parentAccess != nil || mar.AuthorizeFn != nil || slices.ContainsFunc(mar.offSwitches(), resolvesPerRequest)
}

// refuseRequests is middleware for routes the action registers besides its
// callback (its modal form and the form's field actions). A request the action
// denies gets the same answer as on the callback route. actionRoute is the
// route the action's own context factory is registered for.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) refuseRequests(actionRoute string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = callbackerr.Request(r)
			if !mar.needsRequestCheck() && !mar.hasModalTextFns() {
				if slices.ContainsFunc(mar.offSwitches(), isStaticallyTrue) {
					i18n.Error(r.Context(), w, "errors.forbidden", http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			ctx, err := registry.ResolveActionContext[*ActionResolvable[RoutingContext, ButtonContext, T], RoutingContext](w, r, mar, actionRoute)
			if err != nil {
				registry.WriteActionContextError(w, r, err)
				return
			}
			if access := mar.access(ctx); !access.Allowed {
				refuse(w, r, access)
				return
			}
			if mar.hasModalTextFns() {
				r = mar.withModalChrome(r, ctx)
				// A modal text callback that failed: never serve the modal
				// without its text.
				if answerFailure(w, r, "action modal") {
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// buttonContextFor turns an action's routing context into the context its
// button resolves with. They are the same for every action except bulk
// actions, which run with the selected records and render with the table's.
func buttonContextFor[RoutingContext ctxbase.CustomContext, ButtonContext ctxbase.CustomContext, T any](ctx RoutingContext) (ButtonContext, bool) {
	if buttonCtx, ok := any(ctx).(ButtonContext); ok {
		return buttonCtx, true
	}
	if bulk, ok := any(ctx).(*ctxtable.TableBulkAction[T]); ok {
		buttonCtx, ok := any(&ctxtable.Table[T]{Context: bulk.Context, TableRequest: bulk.TableRequest}).(ButtonContext)
		return buttonCtx, ok
	}
	var zero ButtonContext
	return zero, false
}

func resolvesPerRequest[Context ctxbase.CustomContext, V any](value *tools.Resolvable[Context, V]) bool {
	return !value.IsStatic && value.Resolver != nil
}

func isStaticallyTrue[Context ctxbase.CustomContext](value *tools.Resolvable[Context, bool]) bool {
	return value.StaticValue
}
