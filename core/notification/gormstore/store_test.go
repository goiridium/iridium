package gormstore_test

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/gormstore"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type customNotification struct {
	notification.Record
	OrganisationID uint
}

func TestStoreScopesEveryOperationToTheRecipient(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	store := gormstore.New[*customNotification](db)
	if err := store.AutoMigrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	now := time.Now().UTC()
	records := []*customNotification{
		{Record: notification.Record{
			ID: "mine", UserID: "1", Title: "Mine", Type: "info", CreatedAt: now,
			Actions: []notification.ActionInvocation{{ID: "view", Key: "view-notification"}},
		}},
		{Record: notification.Record{ID: "theirs", UserID: "2", Title: "Theirs", Type: "info", CreatedAt: now.Add(time.Second)}},
	}
	if err := store.CreateMany(t.Context(), records); err != nil {
		t.Fatalf("create many: %v", err)
	}

	got, err := store.List(t.Context(), "1", 50)
	if err != nil || len(got) != 1 || got[0].ID != "mine" {
		t.Fatalf("recipient list leaked records: got=%+v err=%v", got, err)
	}
	if len(got[0].Actions) != 1 || got[0].Actions[0].Key != "view-notification" {
		t.Fatalf("action invocations did not survive persistence: %+v", got[0].Actions)
	}
	owned, err := store.Get(t.Context(), "1", "mine")
	if err != nil || owned.ID != "mine" {
		t.Fatalf("owned lookup failed: got=%+v err=%v", owned, err)
	}
	if _, err := store.Get(t.Context(), "2", "mine"); !errors.Is(err, notification.ErrPersistedNotificationNotFound) {
		t.Fatalf("expected cross-user lookup to be hidden, got %v", err)
	}
	if err := store.MarkRead(t.Context(), "1", "theirs", now); !errors.Is(err, notification.ErrPersistedNotificationNotFound) {
		t.Fatalf("expected cross-user mark read to be hidden, got %v", err)
	}
	if err := store.Delete(t.Context(), "1", "theirs"); !errors.Is(err, notification.ErrPersistedNotificationNotFound) {
		t.Fatalf("expected cross-user delete to be hidden, got %v", err)
	}

	count, err := store.UnreadCount(t.Context(), "2")
	if err != nil || count != 1 {
		t.Fatalf("expected other user's row to remain unread, count=%d err=%v", count, err)
	}
	total, err := store.Count(t.Context(), "1")
	if err != nil || total != 1 {
		t.Fatalf("expected one owned notification, count=%d err=%v", total, err)
	}
	if err := store.MarkAllRead(t.Context(), "1", now); err != nil {
		t.Fatalf("mark all read: %v", err)
	}
	count, _ = store.UnreadCount(t.Context(), "1")
	if count != 0 {
		t.Fatalf("expected owned notifications to be read, got %d", count)
	}
	if err := store.DeleteAll(t.Context(), "1"); err != nil {
		t.Fatalf("delete all: %v", err)
	}
	other, err := store.List(t.Context(), "2", 50)
	if err != nil || len(other) != 1 || other[0].ID != "theirs" {
		t.Fatalf("delete all affected another user: got=%+v err=%v", other, err)
	}
}

func TestStoreMigratesTheDefaultModelToASpecificTable(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	store := gormstore.New[*notification.DatabaseNotification](db)
	if err := store.AutoMigrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if !db.Migrator().HasTable(&notification.DatabaseNotification{}) {
		t.Fatal("expected default database_notifications table")
	}
}

// A user's ID is text: a UUID or an identity provider's subject keeps its
// inbox apart from another user's whose ID shares its digits.
func TestStoreKeepsTextUserIDs(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	store := gormstore.New[*notification.DatabaseNotification](db)
	if err := store.AutoMigrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	now := time.Now().UTC()
	ids := []string{"0b9c3f8e-6d1a-4c55-9a43-2f0d4b3c9e11", "auth0|5f1d2", "5", "05"}
	for i, id := range ids {
		record := &notification.DatabaseNotification{Record: notification.Record{
			ID: "n" + strconv.Itoa(i), UserID: id, Title: id, Type: "info", CreatedAt: now,
		}}
		if err := store.Create(t.Context(), record); err != nil {
			t.Fatalf("create for %q: %v", id, err)
		}
	}
	for _, id := range ids {
		got, err := store.List(t.Context(), id, 10)
		if err != nil || len(got) != 1 || got[0].Title != id {
			t.Fatalf("List(%q) = %+v, %v; want only its own notification", id, got, err)
		}
	}
}
