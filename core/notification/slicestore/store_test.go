package slicestore_test

import (
	"sync"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
)

// List and Get hand out records the caller reads after the store's lock is
// released (the inbox renders them), while MarkRead keeps writing the stored
// records under the lock. What they return must be the caller's own copy.
func TestListedRecordsDoNotChangeUnderTheReader(t *testing.T) {
	records := []*notification.Record{
		{ID: "1", UserID: "7", Title: "Invoice paid", CreatedAt: time.Now()},
		{ID: "2", UserID: "7", Title: "Invoice due", CreatedAt: time.Now()},
	}
	store := slicestore.New(&records, nil)

	listed, err := store.List(t.Context(), "7", 10)
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(t.Context(), "7", "1")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.MarkRead(t.Context(), "7", "1", time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, record := range append(listed, got) {
		if record.GetNotificationID() == "1" && record.GetNotificationReadAt() != nil {
			t.Fatal("a record handed to a reader changed when the store marked it read")
		}
	}
	if unread, _ := store.UnreadCount(t.Context(), "7"); unread != 1 {
		t.Fatalf("the store lost the read mark: %d unread, want 1", unread)
	}
}

// The same thing concurrently, for the race detector (go test -race).
func TestListingWhileMarkingReadIsRaceFree(t *testing.T) {
	records := []*notification.Record{
		{ID: "1", UserID: "7", Title: "Invoice paid", CreatedAt: time.Now()},
		{ID: "2", UserID: "7", Title: "Invoice due", CreatedAt: time.Now()},
	}
	store := slicestore.New(&records, nil)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 200 {
			_ = store.MarkRead(t.Context(), "7", "2", time.Now())
		}
	}()
	for range 200 {
		page, _ := store.List(t.Context(), "7", 10)
		for _, record := range page {
			_ = record.GetNotificationReadAt()
		}
	}
	wg.Wait()
}
