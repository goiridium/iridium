package panel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/notification/slicestore"
	"github.com/iridiumgo/iridium/network/sse"
)

type persistedRouteUser struct{ id uint }

func (u persistedRouteUser) GetID() uint                                { return u.id }
func (u persistedRouteUser) GetIdentifier() string                      { return "test" }
func (u persistedRouteUser) GetPasswordHash() string                    { return "" }
func (u persistedRouteUser) GetByID(uint) (user.IUser, error)           { return u, nil }
func (u persistedRouteUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }

func TestPersistedNotificationRoutesEnforceCurrentUserOwnership(t *testing.T) {
	sse.GlobalBroker = nil
	records := []*notification.Record{
		{ID: "mine", UserID: 1, Title: "Mine", Type: "info", CreatedAt: time.Now().UTC()},
		{ID: "theirs", UserID: 2, Title: "Secret", Type: "danger", CreatedAt: time.Now().UTC()},
	}
	centre := notification.NewPersistedCentre(slicestore.New(&records, nil), func() *notification.Record {
		return &notification.Record{}
	})
	p := NewPanel(http.NewServeMux()).PersistedNotifications(centre)

	listRequest := authenticatedNotificationRequest(http.MethodGet, "/ir/notifications", 1)
	listResponse := httptest.NewRecorder()
	p.persistedNotificationList(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("expected list response 200, got %d", listResponse.Code)
	}
	if body := listResponse.Body.String(); !strings.Contains(body, "Mine") || !strings.Contains(body, "1 notification") || strings.Contains(body, "Secret") {
		t.Fatalf("list did not preserve recipient isolation: %s", body)
	}

	deleteRequest := authenticatedNotificationRequest(http.MethodPost, "/ir/notifications/theirs/delete", 1)
	deleteRequest.SetPathValue("id", "theirs")
	deleteResponse := httptest.NewRecorder()
	p.persistedNotificationDelete(deleteResponse, deleteRequest)
	if deleteResponse.Code != http.StatusNotFound {
		t.Fatalf("expected cross-user delete to return 404, got %d", deleteResponse.Code)
	}
	if len(records) != 2 {
		t.Fatalf("cross-user delete changed the store: %+v", records)
	}

	readRequest := authenticatedNotificationRequest(http.MethodPost, "/ir/notifications/mine/read", 1)
	readRequest.SetPathValue("id", "mine")
	readResponse := httptest.NewRecorder()
	p.persistedNotificationMarkRead(readResponse, readRequest)
	if readResponse.Code != http.StatusNoContent {
		t.Fatalf("expected owned mark-read response 204, got %d", readResponse.Code)
	}
	if records[0].ReadAt == nil {
		t.Fatal("expected owned notification to be marked read")
	}
	if readResponse.Header().Get("HX-Trigger") != "persisted-notifications-changed" {
		t.Fatal("expected mutation to refresh the notification UI")
	}
}

func TestPersistedNotificationRoutesRejectMissingUser(t *testing.T) {
	auth.Store = sessions.NewCookieStore([]byte("test-secret"))
	request := httptest.NewRequest(http.MethodGet, "/ir/notifications", nil)
	response := httptest.NewRecorder()
	if _, ok := persistedNotificationUserID(response, request); ok {
		t.Fatal("expected missing user to be rejected")
	}
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.Code)
	}
}

func authenticatedNotificationRequest(method, target string, userID uint) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	ctx := context.WithValue(request.Context(), ctxkeys.User, user.IUser(persistedRouteUser{id: userID}))
	return request.WithContext(ctx)
}
