package notification

import (
	"errors"
	"net/http"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxnotification"
)

func notificationActionContextFromRequest[T any](w http.ResponseWriter, r *http.Request, key string) (*ctxnotification.Action[T], error) {
	base := ctxbase.NewContext(r, w)
	if token := r.URL.Query().Get("token"); token != "" {
		claims, err := decodeTemporaryAction(base.Config(), token)
		expired := errors.Is(err, errNotificationActionExpired)
		if (err != nil && !expired) || claims.Key != key {
			return nil, ErrNotificationActionInvalid
		}
		account, _ := base.User()
		if claims.UserID != "" {
			if account == nil || account.GetID() != claims.UserID {
				return nil, ErrNotificationActionNotFound
			}
		} else if !claims.sentToSession(base.AnonSession()) {
			return nil, ErrNotificationActionNotFound
		}
		if expired {
			// Nothing in the toast can be used any more.
			base.Trigger("toast-burn", map[string]string{"id": claims.ToastID})
			return nil, err
		}
		payload, err := decodeActionPayload[T](claims.Payload)
		if err != nil {
			return nil, err
		}
		return &ctxnotification.Action[T]{
			Context:   base,
			ActionID:  claims.ActionID,
			ActionKey: key,
			Payload:   payload,
			ToastID:   claims.ToastID,
			Token:     token,
		}, nil
	}

	account, _ := base.User()
	if account == nil || account.GetID() == "" {
		return nil, ErrNotificationActionNotFound
	}
	centre := CentreFrom(r.Context())
	if centre == nil {
		return nil, ErrPersistedNotificationsDisabled
	}
	notificationID := r.URL.Query().Get("notification")
	actionID := r.URL.Query().Get("action")
	record, err := centre.Get(r.Context(), account.GetID(), notificationID)
	if err != nil {
		return nil, err
	}
	invocation, ok := findInvocation(record.GetNotificationActions(), actionID, key)
	if !ok {
		return nil, ErrNotificationActionNotFound
	}
	payload, err := decodeActionPayload[T](invocation.Payload)
	if err != nil {
		return nil, err
	}
	return &ctxnotification.Action[T]{
		Context:        base,
		NotificationID: notificationID,
		ActionID:       actionID,
		ActionKey:      key,
		Payload:        payload,
		Persisted:      true,
	}, nil
}

func findInvocation(invocations []ActionInvocation, id, key string) (ActionInvocation, bool) {
	for _, invocation := range invocations {
		if invocation.ID == id && invocation.Key == key {
			return invocation, true
		}
	}
	return ActionInvocation{}, false
}
