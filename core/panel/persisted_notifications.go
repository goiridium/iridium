package panel

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/routes"
	notificationview "github.com/goiridium/iridium/view/core/notification"
)

func persistedNotificationTrigger(panelPath string, unreadCount int64) templ.Component {
	return notificationview.PersistedTrigger(notificationview.PersistedTriggerData{
		BaseURL:     strings.TrimRight(panelPath, "/") + routes.PersistedNotificationsRoute,
		UnreadCount: unreadCount,
	})
}

// persistedNotificationEntry is the bell as an entry of the modern sidebar,
// kept in sight when it is collapsed.
func persistedNotificationEntry(panelPath string, unreadCount int64) templ.Component {
	return notificationview.PersistedEntry(notificationview.PersistedTriggerData{
		BaseURL:     strings.TrimRight(panelPath, "/") + routes.PersistedNotificationsRoute,
		UnreadCount: unreadCount,
	})
}

func persistedNotificationSlideOver(panelPath string) templ.Component {
	return notificationview.PersistedSlideOver(notificationview.PersistedTriggerData{
		BaseURL: strings.TrimRight(panelPath, "/") + routes.PersistedNotificationsRoute,
	})
}

func (a *Panel) registerPersistedNotificationRoutes() {
	if a.persistedNotifications == nil {
		return
	}
	mux := a.generateStack().Auth
	base := routes.PersistedNotificationsRoute
	mux.HandleFunc("GET "+base, a.persistedNotificationList)
	mux.HandleFunc("GET "+base+"/count", a.persistedNotificationCount)
	mux.HandleFunc("POST "+base+"/{id}/read", a.persistedNotificationMarkRead)
	mux.HandleFunc("POST "+base+"/read-all", a.persistedNotificationMarkAllRead)
	mux.HandleFunc("POST "+base+"/{id}/delete", a.persistedNotificationDelete)
	mux.HandleFunc("POST "+base+"/delete-all", a.persistedNotificationDeleteAll)
}

func (a *Panel) registerNotificationActionRoutes() {
	notification.RegisterActionRoutes(a.generateStack().Auth)
}

func (a *Panel) persistedNotificationList(w http.ResponseWriter, r *http.Request) {
	r = callbackerr.Request(r)
	userID, ok := persistedNotificationUserID(w, r)
	if !ok {
		return
	}
	records, err := a.persistedNotifications.List(r.Context(), userID, notification.DefaultPersistedLimit)
	if err != nil {
		i18n.Error(r.Context(), w, "errors.notifications_load", http.StatusInternalServerError)
		return
	}
	total, err := a.persistedNotifications.Count(r.Context(), userID)
	if err != nil {
		i18n.Error(r.Context(), w, "errors.notifications_count", http.StatusInternalServerError)
		return
	}
	ctx := ctxbase.NewContext(r, w)
	items := make([]notificationview.PersistedListItem, 0, len(records))
	for _, record := range records {
		items = append(items, notificationview.PersistedListItem{
			Record:  record,
			Actions: notification.ResolvePersistedActions(&ctx, record),
		})
	}
	// The list renders into a buffer: a callback of an action's button that
	// failed (a HiddenFn) fails the request, and none of the list is sent.
	list := notificationview.PersistedList(strings.TrimRight(a.path, "/")+routes.PersistedNotificationsRoute, items, total)
	err = callbackerr.Render(r.Context(), w, list)
	if failed := callbackerr.Err(r.Context()); failed != nil {
		report.Failed(r, "notification list", failed)
		coreNet.DropHandlerHeaders(w.Header())
		i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(failed), coreNet.ErrorStatus(failed))
		return
	}
	if err != nil {
		report.Errorf(r, "notification list render failed: %w", err)
		i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
	}
}

func (a *Panel) persistedNotificationCount(w http.ResponseWriter, r *http.Request) {
	userID, ok := persistedNotificationUserID(w, r)
	if !ok {
		return
	}
	count, err := a.persistedNotifications.UnreadCount(r.Context(), userID)
	if err != nil {
		i18n.Error(r.Context(), w, "errors.notifications_count", http.StatusInternalServerError)
		return
	}
	_ = notificationview.PersistedCount(count).Render(r.Context(), w)
}

func (a *Panel) persistedNotificationMarkRead(w http.ResponseWriter, r *http.Request) {
	a.persistedNotificationMutation(w, r, func(ctx context.Context, userID string) error {
		return a.persistedNotifications.MarkRead(ctx, userID, r.PathValue("id"))
	})
}

func (a *Panel) persistedNotificationMarkAllRead(w http.ResponseWriter, r *http.Request) {
	a.persistedNotificationMutation(w, r, a.persistedNotifications.MarkAllRead)
}

func (a *Panel) persistedNotificationDelete(w http.ResponseWriter, r *http.Request) {
	a.persistedNotificationMutation(w, r, func(ctx context.Context, userID string) error {
		return a.persistedNotifications.Delete(ctx, userID, r.PathValue("id"))
	})
}

func (a *Panel) persistedNotificationDeleteAll(w http.ResponseWriter, r *http.Request) {
	a.persistedNotificationMutation(w, r, a.persistedNotifications.DeleteAll)
}

func (a *Panel) persistedNotificationMutation(w http.ResponseWriter, r *http.Request, mutate func(context.Context, string) error) {
	userID, ok := persistedNotificationUserID(w, r)
	if !ok {
		return
	}
	if err := mutate(r.Context(), userID); err != nil {
		if errors.Is(err, notification.ErrPersistedNotificationNotFound) {
			i18n.Error(r.Context(), w, "errors.notification_not_found", http.StatusNotFound)
			return
		}
		i18n.Error(r.Context(), w, "errors.notifications_update", http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Trigger", "persisted-notifications-changed")
	w.WriteHeader(http.StatusNoContent)
}

func persistedNotificationUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	ctx := ctxbase.NewContext(r, w)
	account, _ := ctx.User()
	if account == nil || account.GetID() == "" {
		i18n.Error(r.Context(), w, "errors.unauthorized", http.StatusUnauthorized)
		return "", false
	}
	return account.GetID(), true
}
