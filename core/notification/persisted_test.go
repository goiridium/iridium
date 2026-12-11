package notification_test

import (
	"errors"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/network/sse"
)

type persistedTestNotification struct {
	notification.Record
	OrganisationID uint
}

type persistedTestUser struct{ id string }

func (u persistedTestUser) GetID() string                              { return u.id }
func (u persistedTestUser) GetIdentifier() string                      { return "test" }
func (u persistedTestUser) GetPasswordHash() string                    { return "" }
func (u persistedTestUser) GetByID(string) (user.IUser, error)         { return u, nil }
func (u persistedTestUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }

func TestPersistedNotificationLifecycle(t *testing.T) {
	sse.GlobalBroker = nil
	records := make([]*persistedTestNotification, 0)
	store := slicestore.New(&records, nil)
	centre := notification.NewPersistedCentre(store, func() *persistedTestNotification {
		return &persistedTestNotification{OrganisationID: 42}
	})
	notification.SetPersistedCentre(centre)
	t.Cleanup(func() { notification.SetPersistedCentre(nil) })

	recipient := persistedTestUser{id: "7"}
	err := notification.New("Schedule published").
		Description("The evening schedule is ready.").
		Success().
		Actions(notification.ActionInvocation{ID: "view", Key: "view-schedule"}).
		Persist(t.Context(), recipient)
	if err != nil {
		t.Fatalf("persist notification: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected one persisted record, got %d", len(records))
	}
	record := records[0]
	if record.GetNotificationID() == "" || record.GetNotificationUserID() != "7" {
		t.Fatalf("unexpected persisted identity: %+v", record.Record)
	}
	if record.GetNotificationTitle() != "Schedule published" || record.GetNotificationType() != "success" {
		t.Fatalf("notification definition was not copied: %+v", record.Record)
	}
	if actions := record.GetNotificationActions(); len(actions) != 1 || actions[0].Key != "view-schedule" {
		t.Fatalf("notification actions were not persisted: %+v", actions)
	}
	if record.OrganisationID != 42 {
		t.Fatal("expected custom model fields from the factory to survive")
	}

	count, err := centre.UnreadCount(t.Context(), "7")
	if err != nil || count != 1 {
		t.Fatalf("expected one unread notification, count=%d err=%v", count, err)
	}
	total, err := centre.Count(t.Context(), "7")
	if err != nil || total != 1 {
		t.Fatalf("expected one notification, count=%d err=%v", total, err)
	}
	if err := centre.MarkRead(t.Context(), "7", record.GetNotificationID()); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	if record.GetNotificationReadAt() == nil {
		t.Fatal("expected notification to be marked read")
	}
	if err := centre.Delete(t.Context(), "7", record.GetNotificationID()); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected notification to be removed, got %d records", len(records))
	}
}

func TestPersistedNotificationRequiresConfigurationAndRecipient(t *testing.T) {
	notification.SetPersistedCentre(nil)
	if err := notification.New("test").Persist(t.Context(), persistedTestUser{id: "1"}); !errors.Is(err, notification.ErrPersistedNotificationsDisabled) {
		t.Fatalf("expected disabled error, got %v", err)
	}

	records := make([]*notification.Record, 0)
	centre := notification.NewPersistedCentre(slicestore.New(&records, nil), func() *notification.Record {
		return &notification.Record{}
	})
	notification.SetPersistedCentre(centre)
	t.Cleanup(func() { notification.SetPersistedCentre(nil) })
	if err := notification.New("test").Persist(t.Context(), nil); !errors.Is(err, notification.ErrPersistedNotificationRecipient) {
		t.Fatalf("expected recipient error, got %v", err)
	}
	// A user lookup can hand back a typed nil, whose GetID panicked.
	var missing *persistedTestUser
	if err := notification.New("test").Persist(t.Context(), missing); !errors.Is(err, notification.ErrPersistedNotificationRecipient) {
		t.Fatalf("expected recipient error for a typed nil, got %v", err)
	}
	if err := notification.New("test").Persist(t.Context(), persistedTestUser{id: "1"}, missing); !errors.Is(err, notification.ErrPersistedNotificationRecipient) {
		t.Fatalf("expected recipient error for a typed nil in Persist, got %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected nothing stored, got %d records", len(records))
	}
}

func TestPersistedNotificationPersistsForAllUniqueRecipients(t *testing.T) {
	sse.GlobalBroker = nil
	records := make([]*persistedTestNotification, 0)
	centre := notification.NewPersistedCentre(slicestore.New(&records, nil), func() *persistedTestNotification {
		return &persistedTestNotification{OrganisationID: 42}
	})
	notification.SetPersistedCentre(centre)
	t.Cleanup(func() { notification.SetPersistedCentre(nil) })

	err := notification.New("System maintenance").Warning().Persist(t.Context(),
		persistedTestUser{id: "7"},
		persistedTestUser{id: "8"},
		persistedTestUser{id: "7"},
	)
	if err != nil {
		t.Fatalf("persist notification for all recipients: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected one record per unique recipient, got %d", len(records))
	}
	if records[0].UserID != "7" || records[1].UserID != "8" {
		t.Fatalf("unexpected recipient records: %+v", records)
	}
	if records[0].ID == records[1].ID {
		t.Fatal("expected each recipient record to have a unique notification ID")
	}
	for _, record := range records {
		if record.Title != "System maintenance" || record.Type != "warning" || record.OrganisationID != 42 {
			t.Fatalf("notification definition was not copied: %+v", record)
		}
	}
}

func TestPersistedNotificationPersistAllValidatesBeforeWriting(t *testing.T) {
	sse.GlobalBroker = nil
	records := make([]*notification.Record, 0)
	centre := notification.NewPersistedCentre(slicestore.New(&records, nil), func() *notification.Record {
		return &notification.Record{}
	})
	notification.SetPersistedCentre(centre)
	t.Cleanup(func() { notification.SetPersistedCentre(nil) })

	err := notification.New("test").Persist(t.Context(), persistedTestUser{id: "1"}, nil)
	if !errors.Is(err, notification.ErrPersistedNotificationRecipient) {
		t.Fatalf("expected recipient error, got %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected validation to prevent partial writes, got %d records", len(records))
	}
}

func TestPersistedNotificationListIsNewestFirstAndLimited(t *testing.T) {
	now := time.Now().UTC()
	records := []*notification.Record{
		{ID: "older", UserID: "1", CreatedAt: now.Add(-time.Hour)},
		{ID: "other-user", UserID: "2", CreatedAt: now.Add(time.Hour)},
		{ID: "newer", UserID: "1", CreatedAt: now},
	}
	store := slicestore.New(&records, nil)
	got, err := store.List(t.Context(), "1", 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 || got[0].ID != "newer" {
		t.Fatalf("expected only newest owned notification, got %+v", got)
	}
}
