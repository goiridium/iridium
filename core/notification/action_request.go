package notification

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxNotification"
)

func notificationActionContextFromRequest[T any](w http.ResponseWriter, r *http.Request, key string) (*ctxNotification.Action[T], error) {
	base := context.NewContext(r, w)
	if token := r.URL.Query().Get("token"); token != "" {
		claims, err := decodeTemporaryAction(token)
		if err != nil || claims.Key != key {
			return nil, ErrNotificationActionInvalid
		}
		account := base.UserPtr()
		if claims.UserID != 0 {
			if account == nil || account.GetID() != claims.UserID {
				return nil, ErrNotificationActionNotFound
			}
		} else if claims.SessionID == "" || base.GetAnonSession() != claims.SessionID {
			return nil, ErrNotificationActionNotFound
		}
		payload, err := decodeActionPayload[T](claims.Payload)
		if err != nil {
			return nil, err
		}
		return &ctxNotification.Action[T]{
			Context:   base,
			ActionID:  claims.ActionID,
			ActionKey: key,
			Payload:   payload,
			ToastID:   claims.ToastID,
			Token:     token,
		}, nil
	}

	account := base.UserPtr()
	if account == nil || account.GetID() == 0 {
		return nil, ErrNotificationActionNotFound
	}
	centre := GetPersistedCentre()
	if centre == nil {
		return nil, ErrPersistedNotificationsDisabled
	}
	notificationID := r.URL.Query().Get("notification")
	actionID := r.URL.Query().Get("action")
	record, err := centre.Get(account.GetID(), notificationID)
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
	return &ctxNotification.Action[T]{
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
