package actions

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
)

// access is the action's answer to a request: a submenu trigger's, then its
// own Authorize check's, then a 403 when the button is hidden or disabled
// for it, since HiddenFn and DisabledFn may depend on the user or the
// record.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) access(ctx RoutingContext) auth.Response {
	if mar.parentAccess != nil {
		if access := mar.parentAccess(ctx); !access.Allowed {
			return access
		}
	}
	if mar.AuthorizeFn != nil {
		if access := mar.AuthorizeFn(ctx); !access.Allowed {
			return access
		}
	}
	hidden, disabled := &mar.ButtonObj.HiddenBool, &mar.ButtonObj.DisabledBool
	if !resolvesPerRequest(hidden) && !resolvesPerRequest(disabled) {
		return auth.AllowIf(!hidden.StaticValue && !disabled.StaticValue)
	}
	buttonCtx, ok := buttonContextFor[RoutingContext, ButtonContext, T](ctx)
	if !ok {
		logger.Error("action %q: cannot build its button context to check Hidden and Disabled, refusing the request", mar.GetName())
		return auth.Deny("")
	}
	return auth.AllowIf(!hidden.Get(buttonCtx) && !disabled.Get(buttonCtx))
}

// Access is the action's answer to a request: its Authorize (or Can) check,
// denied also when its button is hidden or disabled for it. The routes an
// action registers check it before the callback runs; a route that runs the
// callback itself, such as a notification action's, must check it too, and
// answer a denial with its Refuse.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Access(ctx RoutingContext) auth.Response {
	return mar.access(ctx)
}

// refusesButton reports whether Authorize denies the request the button
// would make, judged with the context the button renders with. That is the
// context the action's route runs with for every action but a bulk one,
// whose check needs the selected records: a bulk action's button is always
// shown, and its route refuses. A check that panics without what only its
// route has (the posted form, a route value) counts as a denial, logged.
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
	return !mar.AuthorizeFn(routingCtx).Allowed
}

// needsRequestCheck reports whether refuses has to look at the request, as
// opposed to settings that are the same for every request.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) needsRequestCheck() bool {
	return mar.parentAccess != nil || mar.AuthorizeFn != nil || resolvesPerRequest(&mar.ButtonObj.HiddenBool) || resolvesPerRequest(&mar.ButtonObj.DisabledBool)
}

// refuseRequests is middleware for routes the action registers besides its
// callback (its modal form and the form's field actions). A request the action
// denies gets the same answer as on the callback route. actionRoute is the
// route the action's own context factory is registered for.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) refuseRequests(actionRoute string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !mar.needsRequestCheck() && !mar.hasModalTextFns() {
				if mar.ButtonObj.HiddenBool.StaticValue || mar.ButtonObj.DisabledBool.StaticValue {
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
				access.Refuse(w, r)
				return
			}
			if mar.hasModalTextFns() {
				r = mar.withModalChrome(r, ctx)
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
