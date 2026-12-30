package notification

import (
	stdcontext "context"
	"net/http"
	"net/url"
	"reflect"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/network/sse"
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
	// PositionStr is where the toast appears; empty means the recipient's
	// default (their user.NotificationPositionProvider position, or else config
	// NotificationPosition, top-right unless set).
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

// Send sends this notification to the current request's account, or to its
// browser when nobody is signed in, wherever they have the app open. The
// response to an htmx request carries it too (InResponse), so the page that
// asked shows it even while its notification stream is down.
func (n *Notification) Send(ctx ctxbase.CustomContext) {
	notify(ctx, n)
}

// SendTo sends this notification to each distinct authenticated recipient.
// ctx is the app's: a request's context, or app.Context's in work done
// outside a request. The toast takes the app's settings (its default position,
// the key its action buttons are signed with) from it.
func (n *Notification) SendTo(ctx stdcontext.Context, recipients ...user.IUser) {
	notifyTo(ctx, n, recipients...)
}

// notifyTo renders and sends a recipient-bound notification to each user.
func notifyTo(from stdcontext.Context, notification *Notification, recipients ...user.IUser) {
	broker := sse.From(from)
	if broker == nil {
		return
	}

	sent := make(map[string]struct{}, len(recipients))
	for _, recipient := range recipients {
		if isNilRecipient(recipient) {
			continue
		}
		userID := recipient.GetID()
		if userID == "" {
			continue
		}
		if _, exists := sent[userID]; exists {
			continue
		}
		sent[userID] = struct{}{}

		ctx := newRecipientNotificationContext(from, recipient)
		cmd := generateNotifyCmd(nil, &ctx, recipient, notification, "")
		broker.SendToUser(userID, "notify", cmd)
	}
}

// DefaultPositionEvent is the SSE event that moves the default toast position
// on a user's open pages; its payload is DefaultPositionSSE.
const DefaultPositionEvent = "notify-default-position"

// DefaultPositionSSE is the payload of DefaultPositionEvent.
type DefaultPositionSSE struct {
	Position string `json:"position"`
}

// SyncDefaultPosition moves the default toast position on the pages each
// recipient already has open to the one they have now (their
// user.NotificationPositionProvider position, or the app's). Call it after a
// user changes where they want toasts; pages loaded afterwards render with the
// new position anyway. Toasts already on screen move with the next one shown.
// ctx is the app's, as SendTo's is.
func SyncDefaultPosition(ctx stdcontext.Context, recipients ...user.IUser) {
	broker := sse.From(ctx)
	if broker == nil {
		return
	}
	sent := make(map[string]struct{}, len(recipients))
	for _, recipient := range recipients {
		if isNilRecipient(recipient) {
			continue
		}
		userID := recipient.GetID()
		if userID == "" {
			continue
		}
		if _, exists := sent[userID]; exists {
			continue
		}
		sent[userID] = struct{}{}
		position := config.From(ctx).GetNotificationPositionFor(recipient)
		broker.SendToUser(userID, DefaultPositionEvent, DefaultPositionSSE{Position: position.String()})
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

func notify(ctx ctxbase.CustomContext, notification *Notification) {
	request := ctxbase.RequestContext(ctx)
	broker, response := sse.From(request), responseToastsFrom(request)
	if broker == nil && response == nil {
		return
	}

	// Try to send to Authenticated User
	account, _ := ctx.User()
	signedIn := account != nil && account.GetID() != ""
	sessionID := ""
	if !signedIn {
		account = nil
		sessionID = ctx.AnonSession()
	}
	cmd := generateNotifyCmd(nil, ctx, account, notification, sessionID)
	response.add(cmd)

	if signedIn {
		broker.SendToUser(account.GetID(), "notify", cmd)
		return
	}

	// Fallback to session ID. This is used if the panel is unauthenticated.
	broker.SendToSession(sessionID, "notify", cmd)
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

// newRecipientNotificationContext is the context a toast for recipient renders
// in: the app's state from the sender's context, and none of the sender's
// request (their user, CSRF token or memos).
func newRecipientNotificationContext(from stdcontext.Context, recipient user.IUser) ctxbase.Context {
	requestContext := config.NewContext(stdcontext.Background(), config.From(from))
	requestContext = stdcontext.WithValue(requestContext, ctxkeys.User, recipient)
	// Render in the recipient's language, as the Lang middleware would for
	// their own requests, not in the sender's or the app's default.
	locale := i18n.DefaultLocale(from)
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
	return ctxbase.NewContext(request, writer)
}

func (n *Notification) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.Notification, n)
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

// GetPosition is where this toast appears for an anonymous session: its own
// position, or the default (config NotificationPosition) of ctx's app when it
// has none. GetPositionFor gives the position for a signed-in recipient.
func (n *Notification) GetPosition(ctx stdcontext.Context) NotificationPosition {
	return n.GetPositionFor(ctx, nil)
}

// GetPositionFor is where this toast appears for recipient: its own position,
// or when it has none the recipient's default (see
// user.NotificationPositionProvider), falling back to that of ctx's app.
func (n *Notification) GetPositionFor(ctx stdcontext.Context, recipient user.IUser) NotificationPosition {
	if n.PositionStr != "" {
		return NotificationPosition(n.PositionStr)
	}
	return config.From(ctx).GetNotificationPositionFor(recipient)
}

// Timeout sets how long the toast shows (5 seconds by default). Zero or less
// keeps it until the user dismisses it, as Sticky does.
func (n *Notification) Timeout(d time.Duration) *Notification {
	n.TimeoutMsInt = int(tools.Milliseconds(d))
	return n
}

// Dismissible shows the toast's close button, as it does by default.
// Dismissible(false) hides it, and the toast closes when its timeout ends. A
// sticky toast keeps its button whatever this says, or nobody could close it.
func (n *Notification) Dismissible(on ...bool) *Notification {
	n.DismissableBool = len(on) == 0 || on[0]
	return n
}

// Sticky keeps the toast until the user closes it, whatever its timeout, and
// gives it a close button. Sticky(false) lets it close when its timeout ends.
// Not to be confused with Persist, which stores it in the notification centre.
func (n *Notification) Sticky(on ...bool) *Notification {
	n.MustBeDismissedBool = len(on) == 0 || on[0]
	return n
}
