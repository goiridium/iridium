package notification

import (
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"sync"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxNotification"
	"github.com/iridiumgo/iridium/core/logger"
)

var actionResolverTypes sync.Map

func (a *registeredNotificationAction[T]) Resolve(ctx context.CustomContext, invocation ActionInvocation, notificationID string, persisted bool, toastID, recipientSessionID string) (actions.IActionConcrete, error) {
	payload, err := decodeActionPayload[T](invocation.Payload)
	if err != nil {
		return nil, err
	}
	actionCtx := &ctxNotification.Action[T]{
		Context:            context.NewContext(ctx.GetRequest(), ctx.GetWriter()),
		NotificationID:     notificationID,
		ActionID:           invocation.ID,
		ActionKey:          invocation.Key,
		Payload:            payload,
		Persisted:          persisted,
		ToastID:            toastID,
		RecipientSessionID: recipientSessionID,
	}
	if !persisted {
		actionCtx.Token, err = encodeTemporaryAction(actionCtx, invocation)
		if err != nil {
			return nil, err
		}
	}
	return a.definition.Resolve(actionCtx), nil
}

func (a *registeredNotificationAction[T]) resolve(ctx context.CustomContext, invocation ActionInvocation, notificationID string, persisted bool, toastID, recipientSessionID string) (actions.IActionConcrete, error) {
	return a.Resolve(ctx, invocation, notificationID, persisted, toastID, recipientSessionID)
}

func registerNotificationActionResolvers[T any]() {
	type resolvable = actions.ActionResolvable[*ctxNotification.Action[T], *ctxNotification.Action[T], any]
	typeKey := reflect.TypeFor[*resolvable]()
	if _, loaded := actionResolverTypes.LoadOrStore(typeKey, struct{}{}); loaded {
		return
	}

	bootstrap.RegisterContextResolver[*resolvable, *actions.ActionConcrete, *ctxNotification.Action[T]](
		notificationActionResolver,
		func(ctx *ctxNotification.Action[T], definition *resolvable) (*actions.ActionConcrete, error) {
			concrete := &actions.ActionConcrete{
				ButtonObj:   definition.ButtonObj.ResolveToConcrete(ctx),
				ActionRoute: definition.ActionRoute,
			}
			slug, err := definition.SlugResolver(concrete.SlugStr)(ctx)
			if err != nil {
				return nil, err
			}
			button := concrete.ButtonObj
			generated := attributes.ActionAttributes(
				slug,
				button.RequiresConfirmationBool,
				button.ConfirmationMessageStr,
				button.ConfirmationTitleStr,
				ctx.GetPanelPath(),
			)
			merged := make(templ.Attributes, len(button.AttributesMap)+len(generated))
			maps.Copy(merged, button.AttributesMap)
			maps.Copy(merged, generated)
			button.AttributesMap = merged
			return concrete, nil
		},
	)

	bootstrap.RegisterActionContextFactoryAllRoutes[*resolvable, *ctxNotification.Action[T]](
		func(w http.ResponseWriter, r *http.Request, definition *resolvable) (*ctxNotification.Action[T], error) {
			return notificationActionContextFromRequest[T](w, r, definition.GetName())
		},
	)
}

func notificationActionSlugResolver(slug string) func(context.CustomSlugContext) (string, error) {
	return func(value context.CustomSlugContext) (string, error) {
		routeValues, ok := value.(interface {
			GetNotificationActionRouteValues() (string, string, string)
		})
		if !ok {
			return "", ErrNotificationActionInvalid
		}
		notificationID, actionID, token := routeValues.GetNotificationActionRouteValues()
		query := url.Values{}
		if token != "" {
			query.Set("token", token)
		} else {
			query.Set("notification", notificationID)
			query.Set("action", actionID)
		}
		return slug + "?" + query.Encode(), nil
	}
}

func resolveActions(ctx context.CustomContext, invocations []ActionInvocation, notificationID string, persisted bool, toastID, recipientSessionID string) []actions.IActionConcrete {
	result := make([]actions.IActionConcrete, 0, len(invocations))
	for _, invocation := range invocations {
		definition, ok := lookupAction(invocation.Key)
		if !ok {
			logger.Warn("notification action is not registered: " + invocation.Key)
			continue
		}
		concrete, err := definition.resolve(ctx, invocation, notificationID, persisted, toastID, recipientSessionID)
		if err != nil {
			logger.Error("notification action could not be resolved: " + err.Error())
			continue
		}
		if concrete == nil || reflect.ValueOf(concrete).IsNil() {
			continue
		}
		result = append(result, concrete)
	}
	return result
}

// ResolvePersistedActions resolves the registered button definitions attached
// to a stored notification for rendering in the notification centre.
func ResolvePersistedActions(ctx context.CustomContext, record PersistedModel) []actions.IActionConcrete {
	return resolveActions(ctx, record.GetNotificationActions(), record.GetNotificationID(), true, "", "")
}
