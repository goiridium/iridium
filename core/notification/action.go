package notification

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"
	"uuid"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
)

const (
	notificationActionResolver     = "notification-action"
	notificationActionRoutePrefix  = routes.PersistedNotificationsRoute + "/actions"
	defaultTemporaryActionLifetime = 24 * time.Hour
	maxActionPayloadBytes          = 8 << 10
)

var notificationActionKeyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

var (
	ErrNotificationActionNotFound = errors.New("notification action not found")
	ErrNotificationActionInvalid  = errors.New("notification action is invalid")
)

// ActionInvocation is the serializable reference attached to a notification.
// Callback and button configuration remain in the registered definition.
type ActionInvocation struct {
	ID       string          `json:"id"`
	Key      string          `json:"key"`
	Payload  json.RawMessage `json:"payload,omitempty"`
	Lifetime time.Duration   `json:"lifetime,omitempty"`
}

// ValidFor overrides how long this temporary notification action may be used
// (24 hours by default). Until then its button can be used more than once by
// the user or anonymous session it was sent to, so an action that must not
// run twice should check the state it changes. Persisted actions are resolved
// from their stored notification instead.
func (a ActionInvocation) ValidFor(duration time.Duration) ActionInvocation {
	if duration <= 0 {
		panic("notification action lifetime must be greater than zero")
	}
	a.Lifetime = duration
	return a
}

// IAction is a type-erased notification action definition. Register returns
// this interface so notification creation does not expose nested generics.
type IAction interface {
	GetName() string
	Invocation(payload ...any) ActionInvocation
}

// Action is a button on a notification, whose callback gets the payload T the
// notification carries.
type Action[T any] = actions.ActionResolvable[*ctxnotification.Action[T], *ctxnotification.Action[T], any]

// NewAction creates a notification action with the existing ActionResolvable
// implementation and a dedicated notification action context.
func NewAction[T any](key string, callback func(ctx *ctxnotification.Action[T]) error) *Action[T] {
	if callback == nil {
		panic("notification action callback cannot be nil")
	}
	if !notificationActionKeyPattern.MatchString(key) {
		panic("notification action key must contain only lowercase letters, numbers, hyphens, and underscores")
	}
	registerNotificationActionResolvers[T]()
	definition := actions.NewAction[*ctxnotification.Action[T], any](key, notificationActionResolver, "")
	definition.Resolver = notificationActionResolver
	definition.ActionRoute.SlugStr = notificationActionRoute(key)
	definition.SetSlugResolver(notificationActionSlugResolver)
	definition.CallbackFn = func(ctx *ctxnotification.Action[T]) error {
		if err := callback(ctx); err != nil {
			return err
		}
		if ctx.Persisted {
			ctx.Trigger(sse.NotificationsChangedEvent, nil)
			return nil
		}
		ctx.Trigger("toast-burn", map[string]string{"id": ctx.ToastID})
		return nil
	}
	return definition
}

func notificationActionRoute(key string) string {
	return notificationActionRoutePrefix + "/" + key + "/invoke"
}

// Invoke binds at most one JSON-serializable payload to an action.
func Invoke(action IAction, payload ...any) ActionInvocation {
	if action == nil {
		panic("notification action cannot be nil")
	}
	return action.Invocation(payload...)
}

func (a *registeredNotificationAction[T]) GetName() string {
	return a.definition.GetName()
}

func (a *registeredNotificationAction[T]) Invocation(payload ...any) ActionInvocation {
	if len(payload) > 1 {
		panic("notification actions accept at most one payload")
	}
	var value any = struct{}{}
	if len(payload) == 1 {
		value = payload[0]
	}
	data, err := json.Marshal(value)
	if err != nil {
		panic("notification action payload could not be encoded: " + err.Error())
	}
	if len(data) > maxActionPayloadBytes {
		// The size depends on the data (a comment, a file name), so a large
		// one must not take the request down with it: the notification goes
		// out without this action (Notification.Actions skips it).
		logger.Error("notification action %q: payload is %d bytes, over the 8 KiB limit; the action is left off the notification", a.GetName(), len(data))
		return ActionInvocation{}
	}
	return ActionInvocation{ID: uuid.New().String(), Key: a.GetName(), Payload: data}
}

func decodeActionPayload[T any](data json.RawMessage) (T, error) {
	var payload T
	if len(data) == 0 {
		data = json.RawMessage(`{}`)
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return payload, fmt.Errorf("decode notification action payload: %w", err)
	}
	return payload, nil
}
