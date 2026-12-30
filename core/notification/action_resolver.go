package notification

import (
	"fmt"
	"maps"
	"net/url"
	"reflect"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/attributes"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

var actionResolverTypes registry.Registrations

func (a *registeredNotificationAction[T]) Resolve(ctx ctxbase.CustomContext, invocation ActionInvocation, notificationID string, persisted bool, toastID, recipientSessionID string) (actions.IActionConcrete, error) {
	payload, err := decodeActionPayload[T](invocation.Payload)
	if err != nil {
		return nil, err
	}
	actionCtx := &ctxnotification.Action[T]{
		Context:            ctxbase.NewContext(ctx.GetRequest(), ctx.GetWriter()),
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

func (a *registeredNotificationAction[T]) resolve(ctx ctxbase.CustomContext, invocation ActionInvocation, notificationID string, persisted bool, toastID, recipientSessionID string) (actions.IActionConcrete, error) {
	return a.Resolve(ctx, invocation, notificationID, persisted, toastID, recipientSessionID)
}

func registerNotificationActionResolvers[T any]() {
	type resolvable = actions.ActionResolvable[*ctxnotification.Action[T], *ctxnotification.Action[T], any]
	actionResolverTypes.Do(reflect.TypeFor[*resolvable](), func() {
		registry.RegisterContextResolver[*resolvable, *actions.ActionConcrete, *ctxnotification.Action[T]](
			notificationActionResolver,
			func(ctx *ctxnotification.Action[T], definition *resolvable) (*actions.ActionConcrete, error) {
				concrete := &actions.ActionConcrete{
					ButtonObj:   definition.ButtonObj.ResolveToConcrete(ctx),
					ActionRoute: definition.ActionRoute,
				}
				slug, err := definition.SlugResolver(concrete.SlugStr)(ctx)
				if err != nil {
					return nil, err
				}
				button := concrete.ButtonObj
				generated := attributes.WithConfirmationButton(attributes.ActionAttributes(
					slug,
					button.RequiresConfirmationBool,
					button.ConfirmationMessageStr,
					button.ConfirmationTitleStr,
					ctx.PanelPath(),
					ctx.GetRequest().Context(),
				), button.ConfirmationButtonLabelStr)
				merged := make(templ.Attributes, len(button.AttributesMap)+len(generated))
				maps.Copy(merged, button.AttributesMap)
				maps.Copy(merged, generated)
				if !ctx.Persisted && ctx.PanelPath() == "" {
					merged["data-ir-panel-relative-action"] = true
				}
				button.AttributesMap = merged
				return concrete, nil
			},
		)
	})
}

func notificationActionSlugResolver(slug string) func(ctxbase.CustomContext) (string, error) {
	return func(value ctxbase.CustomContext) (string, error) {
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

func resolveActions(ctx ctxbase.CustomContext, invocations []ActionInvocation, notificationID string, persisted bool, toastID, recipientSessionID string) []actions.IActionConcrete {
	result := make([]actions.IActionConcrete, 0, len(invocations))
	for _, invocation := range invocations {
		definition, ok := lookupAction(invocation.Key)
		if !ok {
			logger.Warn("notification action is not registered: " + invocation.Key)
			continue
		}
		concrete, err := definition.resolve(ctx, invocation, notificationID, persisted, toastID, recipientSessionID)
		if err != nil {
			report.Failed(ctx.GetRequest(), fmt.Sprintf("building the button of notification action %q", invocation.Key), err)
			continue
		}
		if concrete == nil || reflect.ValueOf(concrete).IsNil() {
			continue
		}
		result = append(result, concrete)
	}
	// A button callback that failed (a HiddenFn) fails the request and left
	// zero values: none of the buttons is shown, as one may be hidden.
	if tools.CallbackSkipped(ctx) {
		return nil
	}
	return result
}

// ResolvePersistedActions resolves the registered button definitions attached
// to a stored notification for rendering in the notification centre.
func ResolvePersistedActions(ctx ctxbase.CustomContext, record PersistedModel) []actions.IActionConcrete {
	return resolveActions(ctx, record.GetNotificationActions(), record.GetNotificationID(), true, "", "")
}
