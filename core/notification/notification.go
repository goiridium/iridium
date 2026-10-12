package notification

import (
	stdcontext "context"
	"net/http"
	"net/url"
	"reflect"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/sse"
)

// Notification represents a user-facing notification that can be dispatched
// over SSE to an authenticated user or anonymous session.
type Notification struct {
	TitleStr            string
	DescriptionStr      string
	TypeStr             string
	IconObj             *icon.Icon
	TimeoutMsInt        int
	DismissableBool     bool
	MustBeDismissedBool bool
	// PositionStr is where the toast appears; empty means the app's default
	// (config NotificationPosition, top-right unless set).
	PositionStr        string
	ActionsArr         []ActionInvocation
	ResolvedActionsArr []actions.IActionConcrete
	iconOverridden     bool
}

func New(title string) *Notification {
	return &Notification{
		TitleStr:            title,
		TypeStr:             Info.String(),
		IconObj:             icons.Lightbulb,
		TimeoutMsInt:        5000,
		DismissableBool:     true,
		MustBeDismissedBool: false,
	}
}

func (n *Notification) Send(ctx context.CustomContext) {
	Notify(ctx, n)
}

// SendTo sends this notification to each distinct authenticated recipient.
func (n *Notification) SendTo(recipients ...user.IUser) {
	NotifyTo(n, recipients...)
}

// NotifyTo renders and sends a recipient-bound notification to each user.
func NotifyTo(notification *Notification, recipients ...user.IUser) {
	if sse.GlobalBroker == nil {
		return
	}

	sent := make(map[uint]struct{}, len(recipients))
	for _, recipient := range recipients {
		if isNilRecipient(recipient) {
			continue
		}
		userID := recipient.GetID()
		if userID == 0 {
			continue
		}
		if _, exists := sent[userID]; exists {
			continue
		}
		sent[userID] = struct{}{}

		ctx := newRecipientNotificationContext(recipient)
		cmd := generateNotifyCmd(&ctx, notification, "")
		sse.GlobalBroker.SendToUser(userID, "notify", cmd)
	}
}

// isNilRecipient also catches a typed nil, such as a user lookup's
// (*User)(nil), whose methods would panic.
func isNilRecipient(recipient user.IUser) bool {
	if recipient == nil {
		return true
	}
	value := reflect.ValueOf(recipient)
	switch value.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice:
		return value.IsNil()
	}
	return false
}

func Notify(ctx context.CustomContext, notification *Notification) {
	if sse.GlobalBroker == nil {
		return
	}

	// Try to send to Authenticated User
	user := ctx.UserPtr()
	sessionID := ""
	if user == nil || user.GetID() == 0 {
		sessionID = ctx.GetAnonSession()
	}
	cmd := generateNotifyCmd(ctx, notification, sessionID)

	if user != nil && user.GetID() != 0 {
		sse.GlobalBroker.SendToUser(user.GetID(), "notify", cmd)
		return
	}

	// Fallback to session ID. This is used if the panel is unauthenticated.
	sse.GlobalBroker.SendToSession(sessionID, "notify", cmd)
}

type notificationResponseWriter struct {
	header http.Header
}

func (w *notificationResponseWriter) Header() http.Header {
	return w.header
}

func (w *notificationResponseWriter) Write(body []byte) (int, error) {
	return len(body), nil
}

func (w *notificationResponseWriter) WriteHeader(int) {}

func newRecipientNotificationContext(recipient user.IUser) context.Context {
	requestContext := stdcontext.WithValue(stdcontext.Background(), ctxkeys.User, recipient)
	// Render in the recipient's language, as the Lang middleware would for
	// their own requests, not in the sender's or the app's default.
	locale := i18n.DefaultLocale()
	if provider, ok := recipient.(user.LocaleProvider); ok {
		locale = i18n.ResolveLocale(provider.GetLocale(), locale)
	}
	requestContext = stdcontext.WithValue(requestContext, ctxkeys.Locale, locale)
	request := (&http.Request{
		Method: http.MethodGet,
		URL:    &url.URL{Path: "/"},
		Header: make(http.Header),
	}).WithContext(requestContext)
	writer := &notificationResponseWriter{header: make(http.Header)}
	return context.NewContext(request, writer)
}

func (n *Notification) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Notification, n)
}

// Title sets the notification's headline. Equivalent to the title passed to New.
func (n *Notification) Title(title string) *Notification {
	n.TitleStr = title
	return n
}

func (n *Notification) Description(description string) *Notification {
	n.DescriptionStr = description
	return n
}

// Actions attaches registered action invocations to this notification. An
// empty invocation (one Invoke refused, such as an oversized payload) is left
// out.
func (n *Notification) Actions(invocations ...ActionInvocation) *Notification {
	for _, invocation := range invocations {
		if invocation.Key != "" {
			n.ActionsArr = append(n.ActionsArr, invocation)
		}
	}
	return n
}

// Copy returns an independent copy of the notification. The mutable action
// slices are duplicated so mutating the copy (e.g. via Actions(...)) does not
// leak into other forms or definitions sharing the original.
func (n *Notification) Copy() *Notification {
	if n == nil {
		return nil
	}
	cpy := *n
	cpy.ActionsArr = append([]ActionInvocation(nil), n.ActionsArr...)
	cpy.ResolvedActionsArr = append([]actions.IActionConcrete(nil), n.ResolvedActionsArr...)
	return &cpy
}

func (n *Notification) Success() *Notification {
	return n.Type(Success)
}

func (n *Notification) Danger() *Notification {
	return n.Type(Danger)
}

func (n *Notification) Warning() *Notification {
	return n.Type(Warning)
}

func (n *Notification) Info() *Notification {
	return n.Type(Info)
}

func (n *Notification) Type(type_ NotificationType) *Notification {
	n.TypeStr = type_.String()
	if !n.iconOverridden {
		n.IconObj = defaultIcon(type_)
	}
	return n
}

func (n *Notification) Icon(icon *icon.Icon) *Notification {
	n.IconObj = icon
	n.iconOverridden = true
	return n
}

func defaultIcon(type_ NotificationType) *icon.Icon {
	switch type_ {
	case Success:
		return icons.CircleCheck
	case Danger:
		return icons.CircleX
	case Warning:
		return icons.CircleAlert
	default:
		return icons.Lightbulb
	}
}

func (n *Notification) TopLeft() *Notification {
	return n.Position(TopLeft)
}
func (n *Notification) TopRight() *Notification {
	return n.Position(TopRight)
}
func (n *Notification) BottomLeft() *Notification {
	return n.Position(BottomLeft)
}
func (n *Notification) BottomRight() *Notification {
	return n.Position(BottomRight)
}
func (n *Notification) Top() *Notification {
	return n.Position(Top)
}
func (n *Notification) Bottom() *Notification {
	return n.Position(Bottom)
}

// Position places this toast, whatever the app's default position is.
func (n *Notification) Position(position NotificationPosition) *Notification {
	n.PositionStr = position.String()
	return n
}

// GetPosition is where this toast appears: its own position, or the app's
// default (config NotificationPosition) when it has none.
func (n *Notification) GetPosition() NotificationPosition {
	if n.PositionStr != "" {
		return NotificationPosition(n.PositionStr)
	}
	return config.Config.GetNotificationPosition()
}

// TimeoutMs sets how long the toast shows, in milliseconds (5000 by
// default). Zero or less keeps it until the user dismisses it, as
// MustBeDismissed does.
func (n *Notification) TimeoutMs(timeout int) *Notification {
	n.TimeoutMsInt = timeout
	return n
}

// NotDismissable hides the toast's close button; it closes when its timeout
// ends. A toast that must be dismissed keeps its button.
func (n *Notification) NotDismissable() *Notification {
	n.DismissableBool = false
	return n
}

// MustBeDismissed keeps the toast until the user closes it. It always has a
// close button, even with NotDismissable, or nobody could close it.
func (n *Notification) MustBeDismissed() *Notification {
	n.MustBeDismissedBool = true
	return n
}
